package compiler

import (
	"testing"

	"gsubot/internal/schedule"
)

func TestDiffRoomMoveAndCancel(t *testing.T) {
	base := sampleMaster()
	prev := SnapshotFromMaster(base)

	moved := schedule.CloneMaster(base)
	moved.Faculties[0].Groups[0].Days["monday"][0].Room = "4-30"
	movedSnap := SnapshotFromMaster(moved)

	canceled := schedule.CloneMaster(base)
	canceled.Faculties[0].Groups[0].Days["monday"][0].Canceled = true
	canceled.Faculties[0].Groups[0].Days["monday"][0].CancelReason = "Болезнь преподавателя"
	cancelSnap := SnapshotFromMaster(canceled)

	removed := schedule.CloneMaster(base)
	removed.Faculties[0].Groups[0].Days["monday"] = nil
	removedSnap := SnapshotFromMaster(removed)

	tests := []struct {
		name  string
		next  schedule.Snapshot
		kind  string
		field string
		old   string
		new   string
	}{
		{name: "room moved", next: movedSnap, kind: schedule.ChangeChanged, field: "room", old: "4-1", new: "4-30"},
		{name: "pair canceled", next: cancelSnap, kind: schedule.ChangeChanged, field: "canceled", old: "false", new: "true"},
		{name: "pair removed", next: removedSnap, kind: schedule.ChangeRemoved},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			events := Diff(prev, tt.next)
			if len(events) != 1 {
				t.Fatalf("events=%d %+v", len(events), events)
			}
			ev := events[0]
			if ev.Kind != tt.kind {
				t.Fatalf("kind=%s want %s", ev.Kind, tt.kind)
			}
			if ev.Key.Faculty != "ffit" || ev.Key.Group != "ПФ-11" || ev.Key.Day != "monday" || ev.Key.Pair != 3 {
				t.Fatalf("key=%+v", ev.Key)
			}
			if tt.field == "" {
				return
			}
			found := false
			for _, f := range ev.Fields {
				if f.Field == tt.field && f.OldValue == tt.old && f.NewValue == tt.new {
					found = true
				}
			}
			if !found {
				t.Fatalf("field %s %s->%s not found in %+v", tt.field, tt.old, tt.new, ev.Fields)
			}
		})
	}
}

func TestDiffAddedLesson(t *testing.T) {
	prev := SnapshotFromMaster(sampleMaster())
	nextMaster := sampleMaster()
	nextMaster.Faculties[0].Groups[0].Days["tuesday"] = []schedule.Lesson{{
		Pair: 1, Time: "09:00-10:35", WeekType: "all", Subject: "Физика", Room: "2-2",
	}}
	events := Diff(prev, SnapshotFromMaster(nextMaster))
	if len(events) != 1 || events[0].Kind != schedule.ChangeAdded {
		t.Fatalf("events=%+v", events)
	}
	if events[0].Key.Day != "tuesday" || events[0].New == nil || events[0].New.Subject != "Физика" {
		t.Fatalf("added event=%+v", events[0])
	}
}
