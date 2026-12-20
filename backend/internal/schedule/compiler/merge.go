package compiler

import (
	"fmt"
	"sort"
	"strings"

	"gsubot/internal/schedule"
)

// Merge clones master.yaml and applies overrides in order.
func Merge(master schedule.Master, overrides []schedule.Override) (schedule.Master, error) {
	out := schedule.CloneMaster(master)
	for i, ov := range overrides {
		if err := applyOverride(&out, ov); err != nil {
			return schedule.Master{}, fmt.Errorf("override #%d (%s %s %s pair %d): %w", i+1, ov.Faculty, ov.Group, ov.Day, ov.Pair, err)
		}
	}
	normalizeMaster(&out)
	return out, nil
}

func applyOverride(master *schedule.Master, ov schedule.Override) error {
	group, err := findGroup(master, ov.Faculty, ov.Group)
	if err != nil {
		return err
	}
	if group.Days == nil {
		group.Days = map[string][]schedule.Lesson{}
	}
	day := strings.TrimSpace(ov.Day)
	switch ov.Action {
	case schedule.ActionCancel:
		return cancelLessons(group, day, ov)
	case schedule.ActionReplace:
		return replaceLessons(group, day, ov)
	case schedule.ActionAdd:
		return addLesson(group, day, ov)
	default:
		return fmt.Errorf("unknown action %q", ov.Action)
	}
}

func findGroup(master *schedule.Master, faculty, group string) (*schedule.Group, error) {
	for i := range master.Faculties {
		if master.Faculties[i].Slug != faculty {
			continue
		}
		for j := range master.Faculties[i].Groups {
			if master.Faculties[i].Groups[j].Name == group {
				return &master.Faculties[i].Groups[j], nil
			}
		}
		return nil, fmt.Errorf("group %q not found in faculty %q", group, faculty)
	}
	return nil, fmt.Errorf("faculty %q not found", faculty)
}

func matchLesson(lesson schedule.Lesson, ov schedule.Override) bool {
	if lesson.Pair != ov.Pair {
		return false
	}
	if ov.Subgroup != nil && lesson.Subgroup != *ov.Subgroup {
		return false
	}
	if ov.WeekType == "" {
		return true
	}
	if lesson.WeekType == ov.WeekType {
		return true
	}
	// An "all" lesson occupies both weeks; a week-specific override matches it.
	return lesson.WeekType == schedule.WeekAll || lesson.WeekType == ""
}

func cancelLessons(group *schedule.Group, day string, ov schedule.Override) error {
	lessons := group.Days[day]
	matched := 0
	next := make([]schedule.Lesson, 0, len(lessons)+1)
	for _, lesson := range lessons {
		if !matchLesson(lesson, ov) {
			next = append(next, lesson)
			continue
		}
		matched++
		updated, leftover := splitWeek(lesson, ov.WeekType)
		updated.Canceled = true
		updated.CancelReason = ov.Reason
		next = append(next, updated)
		if leftover != nil {
			next = append(next, *leftover)
		}
	}
	if matched == 0 {
		return fmt.Errorf("cancel target not found")
	}
	group.Days[day] = next
	return nil
}

func replaceLessons(group *schedule.Group, day string, ov schedule.Override) error {
	lessons := group.Days[day]
	matched := 0
	next := make([]schedule.Lesson, 0, len(lessons)+1)
	for _, lesson := range lessons {
		if !matchLesson(lesson, ov) {
			next = append(next, lesson)
			continue
		}
		matched++
		updated, leftover := splitWeek(lesson, ov.WeekType)
		applyPatch(&updated, ov.Data)
		next = append(next, updated)
		if leftover != nil {
			next = append(next, *leftover)
		}
	}
	if matched == 0 {
		return fmt.Errorf("replace target not found")
	}
	group.Days[day] = next
	return nil
}

func addLesson(group *schedule.Group, day string, ov schedule.Override) error {
	lesson := schedule.Lesson{
		Pair:     ov.Pair,
		WeekType: ov.WeekType,
		Time:     schedule.PairTimes[ov.Pair],
	}
	if lesson.WeekType == "" {
		lesson.WeekType = schedule.WeekAll
	}
	if ov.Subgroup != nil {
		lesson.Subgroup = *ov.Subgroup
	}
	applyPatch(&lesson, ov.Data)
	if lesson.Time == "" {
		lesson.Time = schedule.PairTimes[lesson.Pair]
	}
	if lesson.WeekType == "" {
		lesson.WeekType = schedule.WeekAll
	}
	for _, existing := range group.Days[day] {
		if existing.Pair == lesson.Pair && existing.WeekType == lesson.WeekType && existing.Subgroup == lesson.Subgroup && !existing.Canceled {
			return fmt.Errorf("add target already occupied")
		}
	}
	group.Days[day] = append(group.Days[day], lesson)
	return nil
}

func splitWeek(lesson schedule.Lesson, want string) (schedule.Lesson, *schedule.Lesson) {
	week := lesson.WeekType
	if week == "" {
		week = schedule.WeekAll
	}
	if want == "" || want == week || week != schedule.WeekAll {
		lesson.WeekType = week
		return lesson, nil
	}
	other := lesson
	lesson.WeekType = want
	if want == schedule.WeekUpper {
		other.WeekType = schedule.WeekLower
	} else {
		other.WeekType = schedule.WeekUpper
	}
	return lesson, &other
}

func applyPatch(lesson *schedule.Lesson, patch schedule.LessonPatch) {
	if patch.Pair != nil {
		lesson.Pair = *patch.Pair
	}
	if patch.Time != nil {
		lesson.Time = *patch.Time
	}
	if patch.WeekType != nil {
		lesson.WeekType = *patch.WeekType
	}
	if patch.Subgroup != nil {
		lesson.Subgroup = *patch.Subgroup
	}
	if patch.Subject != nil {
		lesson.Subject = *patch.Subject
	}
	if patch.Type != nil {
		lesson.Type = schedule.NormalizeLessonType(*patch.Type)
	}
	if patch.Teacher != nil {
		lesson.Teacher = *patch.Teacher
	}
	if patch.Room != nil {
		lesson.Room = *patch.Room
	}
}

func normalizeMaster(master *schedule.Master) {
	for i := range master.Faculties {
		for j := range master.Faculties[i].Groups {
			g := &master.Faculties[i].Groups[j]
			for day, lessons := range g.Days {
				for k := range lessons {
					if lessons[k].WeekType == "" {
						lessons[k].WeekType = schedule.WeekAll
					}
					if lessons[k].Time == "" {
						lessons[k].Time = schedule.PairTimes[lessons[k].Pair]
					}
					lessons[k].Type = schedule.NormalizeLessonType(lessons[k].Type)
				}
				sortLessons(lessons)
				g.Days[day] = lessons
			}
		}
	}
}

func sortLessons(lessons []schedule.Lesson) {
	sort.SliceStable(lessons, func(i, j int) bool {
		if lessons[i].Pair != lessons[j].Pair {
			return lessons[i].Pair < lessons[j].Pair
		}
		if lessons[i].WeekType != lessons[j].WeekType {
			return lessons[i].WeekType < lessons[j].WeekType
		}
		return lessons[i].Subgroup < lessons[j].Subgroup
	})
}
