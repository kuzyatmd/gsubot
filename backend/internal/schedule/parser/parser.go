package parser

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"

	"gsubot/internal/schedule"
)

// ParseFile parses a faculty workbook into normalized group schedules.
// Broken files return an error; the caller decides whether to skip them.
func ParseFile(path, facultyHint string, log *slog.Logger) ([]schedule.GroupSchedule, error) {
	if log == nil {
		log = slog.Default()
	}
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".xlsx":
		return parseXLSX(path, facultyHint, log)
	case ".xls":
		return nil, fmt.Errorf("legacy .xls is not supported, convert to .xlsx: %s", path)
	default:
		return nil, fmt.Errorf("unsupported schedule file type %q", ext)
	}
}

func parseXLSX(path, facultyHint string, log *slog.Logger) ([]schedule.GroupSchedule, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, fmt.Errorf("open xlsx: %w", err)
	}
	defer func() { _ = f.Close() }()

	var out []schedule.GroupSchedule
	seen := map[string]struct{}{}
	for _, sheet := range f.GetSheetList() {
		visible, err := f.GetSheetVisible(sheet)
		if err != nil {
			log.Warn("cannot read sheet visibility", "file", path, "sheet", sheet, "error", err)
			continue
		}
		if !visible {
			continue
		}
		if strings.Contains(strings.ToLower(sheet), "копия") {
			log.Info("skipping duplicate sheet", "file", path, "sheet", sheet)
			continue
		}
		groups, err := parseSheet(f, sheet, facultyHint, log)
		if err != nil {
			log.Warn("skipping sheet", "file", path, "sheet", sheet, "error", err)
			continue
		}
		for _, g := range groups {
			key := g.FacultySlug + "/" + schedule.Slug(g.Group)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			out = append(out, g)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no groups parsed from %s", path)
	}
	return out, nil
}

type groupCol struct {
	Name   string
	Course int
	C1, C2 int
}

func parseSheet(f *excelize.File, sheet, facultyHint string, log *slog.Logger) ([]schedule.GroupSchedule, error) {
	g, err := loadSheetGrid(f, sheet)
	if err != nil {
		return nil, err
	}
	if g.rows == 0 {
		return nil, fmt.Errorf("empty sheet")
	}

	facultyText := collectFacultyText(g)
	info := schedule.LookupFaculty(facultyText, facultyHint)

	headerRow, groups := findGroups(g)
	if headerRow == 0 || len(groups) == 0 {
		return nil, fmt.Errorf("group header row not found")
	}

	byGroup := make(map[string]*schedule.GroupSchedule, len(groups))
	order := make([]string, 0, len(groups))
	for _, gc := range groups {
		course := gc.Course
		if course == 0 {
			course = courseFromGroup(gc.Name)
		}
		byGroup[gc.Name] = &schedule.GroupSchedule{
			Faculty:     info.Full,
			FacultySlug: info.Slug,
			Course:      course,
			Group:       gc.Name,
		}
		order = append(order, gc.Name)
	}

	currentDay := ""
	pairStart := 0
	pairNum := 0
	pairTime := ""
	seqPair := 0

	for r := headerRow + 1; r <= g.rows; r++ {
		if isSignatureRow(g, r) {
			break
		}
		dayCell := parseDay(g.cell(r, 1))
		if dayCell == "" {
			dayCell = parseDay(g.cell(r, 2))
		}
		if dayCell != "" {
			currentDay = dayCell
		}

		timeRaw := firstTimeCell(g, r)
		if p, clock, ok := parsePairTime(timeRaw); ok {
			seqPair++
			pairStart = r
			pairTime = clock
			if p > 0 {
				pairNum = p
			} else {
				pairNum = seqPair
			}
		}

		if currentDay == "" || pairStart == 0 {
			continue
		}

		pairEnd := pairStart
		if pairStart+1 <= g.rows {
			nextTime := firstTimeCell(g, pairStart+1)
			if _, _, ok := parsePairTime(nextTime); !ok && !isSignatureRow(g, pairStart+1) {
				// GSU workbooks store the lower week on the row under the pair time.
				// Day names are merged vertically, so they cannot be used as a stop marker.
				pairEnd = pairStart + 1
			}
		}
		if r != pairStart && r != pairEnd {
			continue
		}
		if r != pairEnd {
			// Wait until the lower-week row so upper/lower can be compared.
			if pairEnd != pairStart {
				continue
			}
		}

		for _, gc := range groups {
			lessons := extractPairLessons(g, gc, pairStart, pairEnd, pairNum, pairTime, log, sheet)
			sched := byGroup[gc.Name]
			for _, lesson := range lessons {
				appendDay(&sched.Days, currentDay, lesson)
			}
		}
	}

	out := make([]schedule.GroupSchedule, 0, len(order))
	for _, name := range order {
		sched := byGroup[name]
		if daysEmpty(sched.Days) {
			log.Warn("group has no lessons", "sheet", sheet, "group", name)
		}
		out = append(out, *sched)
	}
	return out, nil
}

func collectFacultyText(g *grid) string {
	var parts []string
	limit := 3
	if g.rows < limit {
		limit = g.rows
	}
	for r := 1; r <= limit; r++ {
		for c := 1; c <= g.cols; c++ {
			v := collapseSpace(g.cell(r, c))
			if v != "" {
				parts = append(parts, v)
			}
		}
	}
	return strings.Join(parts, " ")
}

func findGroups(g *grid) (int, []groupCol) {
	for r := 1; r <= g.rows && r <= 12; r++ {
		var found []groupCol
		courseByCol := map[int]int{}
		if r > 1 {
			for c := 1; c <= g.cols; c++ {
				if n := parseCourseLabel(g.cell(r-1, c)); n > 0 {
					box := g.mergeAt(r-1, c)
					for cc := box.c1; cc <= box.c2; cc++ {
						courseByCol[cc] = n
					}
				}
			}
		}
		seen := map[int]bool{}
		for c := 1; c <= g.cols; c++ {
			if seen[c] {
				continue
			}
			name := collapseSpace(g.cell(r, c))
			if !looksLikeGroup(name) {
				continue
			}
			box := g.mergeAt(r, c)
			c1, c2 := c, c
			if box.c1 > 0 {
				c1, c2 = box.c1, box.c2
			} else if c+1 <= g.cols && collapseSpace(g.cell(r, c+1)) == "" && !looksLikeGroup(g.cell(r, c+1)) {
				// Typical GSU layout: each group occupies two subgroup columns.
				if c+1 <= g.cols && !looksLikeGroup(collapseSpace(g.cell(r, c+1))) {
					nextHeader := collapseSpace(g.cell(r, c+1))
					if nextHeader == "" {
						c2 = c + 1
					}
				}
			}
			for cc := c1; cc <= c2; cc++ {
				seen[cc] = true
			}
			course := courseByCol[c1]
			if course == 0 {
				course = courseFromGroup(name)
			}
			found = append(found, groupCol{Name: name, Course: course, C1: c1, C2: c2})
		}
		if len(found) >= 1 {
			return r, found
		}
	}
	return 0, nil
}

func firstTimeCell(g *grid, r int) string {
	for _, c := range []int{2, 3, 1} {
		// Time cells are often merged across the upper/lower week rows.
		// Only the origin row starts a new pair.
		if !g.isMergeOrigin(r, c) {
			continue
		}
		v := strings.TrimSpace(g.cell(r, c))
		if _, _, ok := parsePairTime(v); ok {
			return v
		}
	}
	return ""
}

func isSignatureRow(g *grid, r int) bool {
	for c := 1; c <= g.cols && c <= 8; c++ {
		v := strings.ToLower(g.cell(r, c))
		if strings.Contains(v, "декан") || strings.Contains(v, "начальник учебно") {
			return true
		}
	}
	return false
}

func extractPairLessons(g *grid, gc groupCol, pairStart, pairEnd, pairNum int, pairTime string, log *slog.Logger, sheet string) []schedule.Lesson {
	type slot struct {
		c1, c2   int
		subgroup int
	}
	slots := []slot{}
	if gc.C2 > gc.C1 {
		// If the whole pair block is merged across subgroup columns, treat as one lesson.
		top := g.mergeAt(pairStart, gc.C1)
		if top.c1 <= gc.C1 && top.c2 >= gc.C2 {
			slots = append(slots, slot{c1: gc.C1, c2: gc.C2, subgroup: 0})
		} else {
			sub := 1
			for c := gc.C1; c <= gc.C2; c++ {
				box := g.mergeAt(pairStart, c)
				c2 := c
				if box.c2 > c && box.c2 <= gc.C2 {
					c2 = box.c2
				}
				slots = append(slots, slot{c1: c, c2: c2, subgroup: sub})
				sub++
				c = c2
			}
		}
	} else {
		slots = append(slots, slot{c1: gc.C1, c2: gc.C1, subgroup: 0})
	}

	var lessons []schedule.Lesson
	for _, sl := range slots {
		upperRaw := slotText(g, pairStart, sl.c1, sl.c2)
		lowerRaw := ""
		if pairEnd > pairStart {
			lowerRaw = slotText(g, pairEnd, sl.c1, sl.c2)
		}
		upperBox := g.mergeAt(pairStart, sl.c1)
		mergedWeeks := pairEnd > pairStart && upperBox.r1 <= pairStart && upperBox.r2 >= pairEnd

		upper, upperOK := parseLessonCell(upperRaw)
		lower, lowerOK := parseLessonCell(lowerRaw)

		switch {
		case mergedWeeks || (upperOK && lowerOK && sameLesson(upper, lower)):
			if upperOK {
				lessons = append(lessons, toLesson(pairNum, pairTime, "all", upper, sl.subgroup))
			} else if lowerOK {
				lessons = append(lessons, toLesson(pairNum, pairTime, "all", lower, sl.subgroup))
			}
		case upperOK && lowerOK:
			lessons = append(lessons,
				toLesson(pairNum, pairTime, "upper", upper, sl.subgroup),
				toLesson(pairNum, pairTime, "lower", lower, sl.subgroup),
			)
		case upperOK:
			week := "all"
			if pairEnd > pairStart {
				week = "upper"
			}
			lessons = append(lessons, toLesson(pairNum, pairTime, week, upper, sl.subgroup))
		case lowerOK:
			lessons = append(lessons, toLesson(pairNum, pairTime, "lower", lower, sl.subgroup))
		default:
			if strings.TrimSpace(upperRaw) != "" || strings.TrimSpace(lowerRaw) != "" {
				log.Warn("skipping unparsed lesson cell",
					"sheet", sheet,
					"group", gc.Name,
					"cell", cellName(sl.c1, pairStart),
					"value", collapseSpace(upperRaw+" "+lowerRaw),
				)
			}
		}
	}

	if len(lessons) == 2 && lessons[0].Subgroup > 0 && lessons[1].Subgroup > 0 &&
		lessons[0].WeekType == lessons[1].WeekType &&
		lessons[0].Subject == lessons[1].Subject &&
		lessons[0].Teacher == lessons[1].Teacher &&
		lessons[0].Room == lessons[1].Room {
		lessons[0].Subgroup = 0
		return lessons[:1]
	}
	return lessons
}

func slotText(g *grid, row, c1, c2 int) string {
	var parts []string
	seen := map[string]struct{}{}
	for c := c1; c <= c2; c++ {
		v := strings.TrimSpace(g.cell(row, c))
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		parts = append(parts, v)
	}
	return strings.Join(parts, "\n")
}

func sameLesson(a, b parsedCell) bool {
	return a.Subject == b.Subject && a.Teacher == b.Teacher && a.Room == b.Room
}

func toLesson(pair int, clock, week string, cell parsedCell, subgroup int) schedule.Lesson {
	return schedule.Lesson{
		Pair:     pair,
		Time:     clock,
		WeekType: week,
		Subject:  cell.Subject,
		Type:     schedule.NormalizeLessonType(cell.Type),
		Teacher:  cell.Teacher,
		Room:     cell.Room,
		Subgroup: subgroup,
	}
}

func appendDay(d *schedule.Days, day string, lesson schedule.Lesson) {
	d.Set(day, append(d.Get(day), lesson))
}

func daysEmpty(d schedule.Days) bool {
	for _, day := range schedule.ValidDays {
		if len(d.Get(day)) > 0 {
			return false
		}
	}
	return true
}
