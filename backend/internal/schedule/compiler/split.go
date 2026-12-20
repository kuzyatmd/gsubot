package compiler

import (
	"sort"
	"time"

	"gsubot/internal/schedule"
)

// SplitResult is the generated index plus per-group files.
type SplitResult struct {
	Index  schedule.Index
	Groups []schedule.GroupSchedule
}

// Split breaks a merged master tree into per-group schedules and an index.
func Split(master schedule.Master, now time.Time) SplitResult {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	updated := now.UTC().Format(time.RFC3339)
	if master.UpdatedAt != "" {
		updated = master.UpdatedAt
	}

	index := schedule.Index{
		UpdatedAt: updated,
		Groups:    map[string][]schedule.GroupIndex{},
	}
	var groups []schedule.GroupSchedule

	for _, fac := range master.Faculties {
		meta := schedule.FacultyIndex{
			Slug: fac.Slug,
			Name: fac.ShortName,
			Full: fac.Name,
		}
		if meta.Name == "" {
			meta.Name = fac.Name
		}
		for _, g := range fac.Groups {
			item := schedule.GroupSchedule{
				Faculty:     fac.Name,
				FacultySlug: fac.Slug,
				Course:      g.Course,
				Group:       g.Name,
				Semester:    master.Semester,
				UpdatedAt:   updated,
				Days:        schedule.DaysFromMap(g.Days),
			}
			groups = append(groups, item)
			index.Groups[fac.Slug] = append(index.Groups[fac.Slug], schedule.GroupIndex{
				Name:   g.Name,
				Slug:   schedule.Slug(g.Name),
				Course: g.Course,
			})
			if g.Course > 0 && !containsInt(meta.Courses, g.Course) {
				meta.Courses = append(meta.Courses, g.Course)
			}
		}
		sort.Ints(meta.Courses)
		list := index.Groups[fac.Slug]
		sort.Slice(list, func(i, j int) bool {
			if list[i].Course != list[j].Course {
				return list[i].Course < list[j].Course
			}
			return list[i].Name < list[j].Name
		})
		index.Groups[fac.Slug] = list
		index.Faculties = append(index.Faculties, meta)
	}
	sort.Slice(index.Faculties, func(i, j int) bool {
		return index.Faculties[i].Slug < index.Faculties[j].Slug
	})
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].FacultySlug != groups[j].FacultySlug {
			return groups[i].FacultySlug < groups[j].FacultySlug
		}
		if groups[i].Course != groups[j].Course {
			return groups[i].Course < groups[j].Course
		}
		return groups[i].Group < groups[j].Group
	})
	return SplitResult{Index: index, Groups: groups}
}

func containsInt(xs []int, n int) bool {
	for _, x := range xs {
		if x == n {
			return true
		}
	}
	return false
}
