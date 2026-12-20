package compiler

import (
	"strconv"

	"gsubot/internal/schedule"
)

// SnapshotFromMaster flattens a compiled tree into a diff snapshot.
func SnapshotFromMaster(master schedule.Master) schedule.Snapshot {
	snap := schedule.Snapshot{
		Semester:  master.Semester,
		UpdatedAt: master.UpdatedAt,
	}
	for _, fac := range master.Faculties {
		for _, g := range fac.Groups {
			for _, day := range schedule.ValidDays {
				for _, lesson := range g.Days[day] {
					snap.Lessons = append(snap.Lessons, schedule.SnapshotItem{
						Faculty: fac.Slug,
						Group:   g.Name,
						Day:     day,
						Lesson:  lesson,
					})
				}
			}
		}
	}
	return snap
}

// Diff compares two snapshots by (faculty, group, day, pair, week_type, subgroup).
func Diff(prev, next schedule.Snapshot) []schedule.ChangeEvent {
	oldMap := snapshotMap(prev)
	newMap := snapshotMap(next)
	var events []schedule.ChangeEvent

	for key, oldLesson := range oldMap {
		newLesson, ok := newMap[key]
		if !ok {
			cp := oldLesson
			events = append(events, schedule.ChangeEvent{
				Kind: schedule.ChangeRemoved,
				Key:  parseKey(key),
				Old:  &cp,
			})
			continue
		}
		fields := changedFields(oldLesson, newLesson)
		if len(fields) == 0 {
			continue
		}
		oldCopy, newCopy := oldLesson, newLesson
		reason := ""
		if newLesson.Canceled && !oldLesson.Canceled {
			reason = newLesson.CancelReason
		}
		events = append(events, schedule.ChangeEvent{
			Kind:   schedule.ChangeChanged,
			Key:    parseKey(key),
			Old:    &oldCopy,
			New:    &newCopy,
			Fields: fields,
			Reason: reason,
		})
	}
	for key, newLesson := range newMap {
		if _, ok := oldMap[key]; ok {
			continue
		}
		cp := newLesson
		events = append(events, schedule.ChangeEvent{
			Kind: schedule.ChangeAdded,
			Key:  parseKey(key),
			New:  &cp,
		})
	}
	return events
}

func snapshotMap(snap schedule.Snapshot) map[string]schedule.Lesson {
	out := make(map[string]schedule.Lesson, len(snap.Lessons))
	for _, item := range snap.Lessons {
		key := schedule.KeyOf(item.Faculty, item.Group, item.Day, item.Lesson)
		out[key.String()] = item.Lesson
	}
	return out
}

func parseKey(raw string) schedule.LessonKey {
	// faculty|group|day|pair|week|subgroup — group names may theoretically contain '|',
	// so split from the right for the last 4 fields.
	parts := splitKey(raw)
	if len(parts) != 6 {
		return schedule.LessonKey{}
	}
	pair, _ := strconv.Atoi(parts[3])
	sub, _ := strconv.Atoi(parts[5])
	return schedule.LessonKey{
		Faculty:  parts[0],
		Group:    parts[1],
		Day:      parts[2],
		Pair:     pair,
		WeekType: parts[4],
		Subgroup: sub,
	}
}

func splitKey(raw string) []string {
	parts := make([]string, 0, 6)
	start := 0
	for i := 0; i < len(raw); i++ {
		if raw[i] == '|' {
			parts = append(parts, raw[start:i])
			start = i + 1
		}
	}
	parts = append(parts, raw[start:])
	if len(parts) <= 6 {
		return parts
	}
	// Rejoin group name if it contained '|'.
	head := parts[0]
	tail := parts[len(parts)-4:]
	group := parts[1]
	for i := 2; i < len(parts)-4; i++ {
		group += "|" + parts[i]
	}
	return []string{head, group, tail[0], tail[1], tail[2], tail[3]}
}

func changedFields(oldL, newL schedule.Lesson) []schedule.FieldChange {
	var fields []schedule.FieldChange
	add := func(name, oldV, newV string) {
		if oldV != newV {
			fields = append(fields, schedule.FieldChange{Field: name, OldValue: oldV, NewValue: newV})
		}
	}
	add("time", oldL.Time, newL.Time)
	add("subject", oldL.Subject, newL.Subject)
	add("type", oldL.Type, newL.Type)
	add("teacher", oldL.Teacher, newL.Teacher)
	add("room", oldL.Room, newL.Room)
	add("canceled", strconv.FormatBool(oldL.Canceled), strconv.FormatBool(newL.Canceled))
	add("cancel_reason", oldL.CancelReason, newL.CancelReason)
	return fields
}
