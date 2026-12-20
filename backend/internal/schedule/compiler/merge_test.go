package compiler

import (
	"testing"

	"gsubot/internal/schedule"
)

func sampleMaster() schedule.Master {
	return schedule.Master{
		Semester: "2026-2027-1",
		Faculties: []schedule.Faculty{{
			Slug:      "ffit",
			Name:      "Факультет физики и ИТ",
			ShortName: "ФФиИТ",
			Groups: []schedule.Group{{
				Course: 1,
				Name:   "ПФ-11",
				Days: map[string][]schedule.Lesson{
					"monday": {{
						Pair: 3, Time: "12:40-14:15", WeekType: "all", Subgroup: 0,
						Subject: "Основы программирования", Type: "лк",
						Teacher: "Руденков А.С.", Room: "4-1",
					}},
				},
			}},
		}},
	}
}

func TestMergeOverrides(t *testing.T) {
	upper := "upper"
	sub0 := 0
	subject := "Математический анализ"
	typ := "пр"
	teacher := "Немилостивая В.А."
	room := "4-30"
	newSubject := "История"
	newTeacher := "Иванов И.И."
	newRoom := "1-1"

	tests := []struct {
		name      string
		overrides []schedule.Override
		check     func(t *testing.T, got schedule.Master)
	}{
		{
			name: "replace fields",
			overrides: []schedule.Override{{
				Faculty: "ffit", Group: "ПФ-11", Day: "monday", Pair: 3,
				WeekType: "upper", Subgroup: &sub0, Action: "replace",
				Reason: "Болезнь преподавателя",
				Data: schedule.LessonPatch{
					Subject: &subject, Type: &typ, Teacher: &teacher, Room: &room,
				},
			}},
			check: func(t *testing.T, got schedule.Master) {
				lessons := got.Faculties[0].Groups[0].Days["monday"]
				var upperLesson, lowerLesson *schedule.Lesson
				for i := range lessons {
					switch lessons[i].WeekType {
					case "upper":
						upperLesson = &lessons[i]
					case "lower":
						lowerLesson = &lessons[i]
					}
				}
				if upperLesson == nil {
					t.Fatalf("expected upper-week replacement, got %+v", lessons)
				}
				if upperLesson.Subject != subject || upperLesson.Teacher != teacher || upperLesson.Room != room || upperLesson.Type != typ {
					t.Fatalf("replace mismatch: %+v", upperLesson)
				}
				if lowerLesson == nil || lowerLesson.Subject != "Основы программирования" {
					t.Fatalf("lower week should keep original lesson: %+v", lessons)
				}
			},
		},
		{
			name: "cancel marks lesson",
			overrides: []schedule.Override{{
				Faculty: "ffit", Group: "ПФ-11", Day: "monday", Pair: 3,
				Action: "cancel", Reason: "Карантин",
			}},
			check: func(t *testing.T, got schedule.Master) {
				lessons := got.Faculties[0].Groups[0].Days["monday"]
				if len(lessons) != 1 {
					t.Fatalf("lessons=%d", len(lessons))
				}
				if !lessons[0].Canceled || lessons[0].CancelReason != "Карантин" {
					t.Fatalf("cancel mismatch: %+v", lessons[0])
				}
			},
		},
		{
			name: "add new pair",
			overrides: []schedule.Override{{
				Faculty: "ffit", Group: "ПФ-11", Day: "monday", Pair: 4,
				WeekType: upper, Action: "add",
				Data: schedule.LessonPatch{Subject: &newSubject, Teacher: &newTeacher, Room: &newRoom},
			}},
			check: func(t *testing.T, got schedule.Master) {
				lessons := got.Faculties[0].Groups[0].Days["monday"]
				if len(lessons) != 2 {
					t.Fatalf("lessons=%d %+v", len(lessons), lessons)
				}
				found := false
				for _, l := range lessons {
					if l.Pair == 4 && l.Subject == newSubject && l.Teacher == newTeacher && l.Room == newRoom && l.WeekType == "upper" {
						found = true
					}
				}
				if !found {
					t.Fatalf("added lesson not found: %+v", lessons)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Merge(sampleMaster(), tt.overrides)
			if err != nil {
				t.Fatal(err)
			}
			tt.check(t, got)
		})
	}
}

func TestMergeDoesNotMutateOriginal(t *testing.T) {
	master := sampleMaster()
	room := "9-9"
	_, err := Merge(master, []schedule.Override{{
		Faculty: "ffit", Group: "ПФ-11", Day: "monday", Pair: 3, Action: "replace",
		Data: schedule.LessonPatch{Room: &room},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if master.Faculties[0].Groups[0].Days["monday"][0].Room != "4-1" {
		t.Fatal("original master was mutated")
	}
}
