package parser

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/xuri/excelize/v2"

	"gsubot/internal/schedule"
)

func TestParseLessonCell(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		wantOK  bool
		subject string
		teacher string
		room    string
		typ     string
	}{
		{
			name:    "pipes",
			raw:     "Алгоритмы и структуры данных | 2-5.1 | Закревская В.С.",
			wantOK:  true,
			subject: "Алгоритмы и структуры данных",
			teacher: "Закревская В.С.",
			room:    "2-5.1",
		},
		{
			name:    "newlines and lecture room",
			raw:     "Основы психологии и педагогики\nк.3, ауд. 111    Редюк А.Н.",
			wantOK:  true,
			subject: "Основы психологии и педагогики",
			teacher: "Редюк А.Н.",
			room:    "к.3, ауд. 111",
		},
		{
			name:    "practice suffix",
			raw:     "Современные платформы программирования | 2-1пр | Писпанен М.А.",
			wantOK:  true,
			subject: "Современные платформы программирования",
			teacher: "Писпанен М.А.",
			room:    "2-1пр",
			typ:     "Практика",
		},
		{
			name:    "lecture suffix",
			raw:     "Разработка и анализ требований к ПО | 2-1л | Процкая Т.В.",
			wantOK:  true,
			subject: "Разработка и анализ требований к ПО",
			teacher: "Процкая Т.В.",
			room:    "2-1л",
			typ:     "Лекция",
		},
		{
			name:   "empty",
			raw:    "   \n  ",
			wantOK: false,
		},
		{
			name:    "subject only",
			raw:     "Физическая культура",
			wantOK:  true,
			subject: "Физическая культура",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseLessonCell(tt.raw)
			if ok != tt.wantOK {
				t.Fatalf("ok=%v want %v (%+v)", ok, tt.wantOK, got)
			}
			if !tt.wantOK {
				return
			}
			if got.Subject != tt.subject {
				t.Errorf("subject=%q want %q", got.Subject, tt.subject)
			}
			if got.Teacher != tt.teacher {
				t.Errorf("teacher=%q want %q", got.Teacher, tt.teacher)
			}
			if got.Room != tt.room {
				t.Errorf("room=%q want %q", got.Room, tt.room)
			}
			if tt.typ != "" && got.Type != tt.typ {
				t.Errorf("type=%q want %q", got.Type, tt.typ)
			}
		})
	}
}

func TestParsePairTime(t *testing.T) {
	pair, clock, ok := parsePairTime("0.375")
	if !ok || pair != 1 || clock != "09:00-10:35" {
		t.Fatalf("excel fraction: pair=%d clock=%s ok=%v", pair, clock, ok)
	}
	pair, clock, ok = parsePairTime("10:45 - 12:20")
	if !ok || pair != 2 || clock != "10:45-12:20" {
		t.Fatalf("range: pair=%d clock=%s ok=%v", pair, clock, ok)
	}
}

func TestParseWorkbookMergedWeeksAndEmptyPairs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "fmtp.xlsx")
	if err := writeFixtureWorkbook(path); err != nil {
		t.Fatal(err)
	}

	groups, err := ParseFile(path, "fmtp", slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 2 {
		t.Fatalf("groups=%d want 2", len(groups))
	}

	var po schedule.GroupSchedule
	for _, g := range groups {
		if g.Group == "ПО-21" {
			po = g
		}
	}
	if po.Group == "" {
		t.Fatal("ПО-21 not found")
	}
	if po.FacultySlug != "fmtp" || po.Course != 2 {
		t.Fatalf("faculty/course = %s/%d", po.FacultySlug, po.Course)
	}
	if len(po.Days.Monday) == 0 {
		t.Fatal("expected monday lessons")
	}

	var all, upper, lower *schedule.Lesson
	for i := range po.Days.Monday {
		l := &po.Days.Monday[i]
		switch {
		case l.Pair == 1 && l.WeekType == "all":
			all = l
		case l.Pair == 2 && l.WeekType == "upper":
			upper = l
		case l.Pair == 2 && l.WeekType == "lower":
			lower = l
		case l.Pair == 3:
			t.Fatalf("empty pair 3 should be skipped: %+v", l)
		}
	}
	if all == nil {
		t.Fatal("merged pair should be week_type=all")
	}
	if all.Subject != "Алгоритмы и структуры данных" || all.Teacher != "Иванов И.И." || all.Room != "4-205" {
		t.Fatalf("merged lesson = %+v", all)
	}
	if all.Time != "09:00-10:35" {
		t.Fatalf("time=%q", all.Time)
	}
	if upper == nil || upper.Subject != "Базы данных" {
		t.Fatalf("upper week = %+v", upper)
	}
	if lower == nil || lower.Subject != "Операционные системы" {
		t.Fatalf("lower week = %+v", lower)
	}
}

func TestParseBrokenFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "broken.xlsx")
	if err := os.WriteFile(path, []byte("this is not excel"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := ParseFile(path, "fmtp", slog.Default())
	if err == nil {
		t.Fatal("expected error for broken file")
	}
}

func TestParseRealFMTPFixture(t *testing.T) {
	path := filepath.Join("testdata", "fmtp-main.xlsx")
	if _, err := os.Stat(path); err != nil {
		t.Skip("real fixture is not available")
	}
	groups, err := ParseFile(path, "fmtp", slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) < 10 {
		t.Fatalf("expected many groups, got %d", len(groups))
	}
	var itp schedule.GroupSchedule
	for _, g := range groups {
		if g.Group == "ИТП-21" {
			itp = g
			break
		}
	}
	if itp.Group == "" {
		t.Fatal("ИТП-21 not parsed from real workbook")
	}
	if itp.Course != 2 {
		t.Fatalf("course=%d", itp.Course)
	}
	if itp.FacultySlug != "fmtp" {
		t.Fatalf("slug=%s", itp.FacultySlug)
	}
	if len(itp.Days.Monday) == 0 {
		t.Fatal("ИТП-21 monday is empty")
	}
	found := false
	lower := false
	for _, l := range itp.Days.Monday {
		if l.Subject != "" && l.Pair > 0 && l.Time != "" {
			found = true
		}
		if l.WeekType == "lower" {
			lower = true
		}
	}
	if !found {
		t.Fatalf("monday lessons look empty: %+v", itp.Days.Monday)
	}
	if !lower {
		t.Fatalf("expected at least one lower-week lesson for ИТП-21 monday: %+v", itp.Days.Monday)
	}

	var itp11 schedule.GroupSchedule
	for _, g := range groups {
		if g.Group == "ИТП-11" {
			itp11 = g
			break
		}
	}
	if itp11.Group == "" {
		t.Fatal("ИТП-11 not parsed from real workbook")
	}
	assertNoDuplicateLessons(t, itp11)
	if len(itp11.Days.Monday) == 0 {
		t.Fatal("ИТП-11 monday is empty")
	}
	for i := 1; i < len(itp11.Days.Monday); i++ {
		prev, cur := itp11.Days.Monday[i-1], itp11.Days.Monday[i]
		if prev.Pair == cur.Pair && prev.Subject == cur.Subject && prev.Teacher == cur.Teacher && prev.Room == cur.Room && prev.WeekType == cur.WeekType && prev.Subgroup == cur.Subgroup {
			t.Fatalf("ИТП-11 monday has duplicated lesson: %+v", cur)
		}
	}
}

func assertNoDuplicateLessons(t *testing.T, sched schedule.GroupSchedule) {
	t.Helper()
	days := map[string][]schedule.Lesson{
		"monday": sched.Days.Monday, "tuesday": sched.Days.Tuesday, "wednesday": sched.Days.Wednesday,
		"thursday": sched.Days.Thursday, "friday": sched.Days.Friday, "saturday": sched.Days.Saturday,
		"sunday": sched.Days.Sunday,
	}
	for day, lessons := range days {
		seen := map[string]struct{}{}
		for _, l := range lessons {
			key := fmt.Sprintf("%d|%s|%s|%s|%s|%s|%d", l.Pair, l.Time, l.WeekType, l.Subject, l.Teacher, l.Room, l.Subgroup)
			if _, ok := seen[key]; ok {
				t.Fatalf("%s %s duplicated lesson: %+v", sched.Group, day, l)
			}
			seen[key] = struct{}{}
		}
	}
}

func writeFixtureWorkbook(path string) error {
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)
	_ = f.SetSheetName(sheet, "1 сем")
	sheet = "1 сем"

	_ = f.SetCellValue(sheet, "A1", "Расписание занятий факультета математики и технологий программирования")
	_ = f.MergeCell(sheet, "A1", "F1")
	_ = f.SetCellValue(sheet, "C2", "2 курс")
	_ = f.MergeCell(sheet, "C2", "F2")
	_ = f.SetCellValue(sheet, "C3", "ПО-21")
	_ = f.MergeCell(sheet, "C3", "D3")
	_ = f.SetCellValue(sheet, "E3", "ПО-22")
	_ = f.MergeCell(sheet, "E3", "F3")

	_ = f.SetCellValue(sheet, "A4", "Понедельник")
	_ = f.MergeCell(sheet, "A4", "A9")

	// Pair 1: merged upper+lower => all
	_ = f.SetCellValue(sheet, "B4", 0.375)
	_ = f.SetCellValue(sheet, "C4", "Алгоритмы и структуры данных\n4-205\nИванов И.И.")
	_ = f.MergeCell(sheet, "C4", "D5")
	_ = f.SetCellValue(sheet, "E4", "Физическая культура")
	_ = f.MergeCell(sheet, "E4", "F5")

	// Pair 2: upper / lower
	_ = f.SetCellValue(sheet, "B6", 0.4479166666666667)
	_ = f.SetCellValue(sheet, "C6", "Базы данных | 3-3 | Кузьменков Д.С.")
	_ = f.MergeCell(sheet, "C6", "D6")
	_ = f.SetCellValue(sheet, "C7", "Операционные системы | 3-1 | Чагочкин А.А.")
	_ = f.MergeCell(sheet, "C7", "D7")

	// Pair 3: empty
	_ = f.SetCellValue(sheet, "B8", 0.5277777777777778)

	return f.SaveAs(path)
}
