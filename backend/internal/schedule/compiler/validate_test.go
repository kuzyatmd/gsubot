package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gsubot/internal/schedule"
	"gsubot/internal/schedule/repo"
)

func TestValidateBrokenYAMLDoesNotOverwrite(t *testing.T) {
	dir := t.TempDir()
	store := repo.NewStore(dir)
	if err := os.MkdirAll(filepath.Join(dir, "raw"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "schedules", "ffit"), 0o755); err != nil {
		t.Fatal(err)
	}
	working := filepath.Join(dir, "schedules", "ffit", "pf-11.yaml")
	original := []byte("faculty: keep-me\n")
	if err := os.WriteFile(working, original, 0o644); err != nil {
		t.Fatal(err)
	}

	validMaster := []byte(`
semester: "2026-2027-1"
faculties:
  - slug: "ffit"
    name: "Факультет физики и ИТ"
    short_name: "ФФиИТ"
    groups:
      - course: 1
        name: "ПФ-11"
        days:
          monday:
            - pair: 3
              time: "12:40-14:15"
              week_type: "all"
              subgroup: 0
              subject: "Основы программирования"
              type: "лк"
              teacher: "Руденков А.С."
              room: "4-1"
`)

	tests := []struct {
		name      string
		master    []byte
		overrides []byte
		want      string
	}{
		{
			name:   "broken master yaml",
			master: []byte("faculties: [\n  - slug: ffit\n"),
			want:   "invalid YAML",
		},
		{
			name: "invalid pair",
			master: []byte(`
faculties:
  - slug: "ffit"
    name: "ФФиИТ"
    groups:
      - course: 1
        name: "ПФ-11"
        days:
          monday:
            - pair: 9
              week_type: "all"
              subject: "X"
`),
			want: "pair must be 1..7",
		},
		{
			name: "invalid day",
			master: []byte(`
faculties:
  - slug: "ffit"
    name: "ФФиИТ"
    groups:
      - course: 1
        name: "ПФ-11"
        days:
          someday:
            - pair: 1
              week_type: "all"
              subject: "X"
`),
			want: "invalid day",
		},
		{
			name: "invalid week_type",
			master: []byte(`
faculties:
  - slug: "ffit"
    name: "ФФиИТ"
    groups:
      - course: 1
        name: "ПФ-11"
        days:
          monday:
            - pair: 1
              week_type: "middle"
              subject: "X"
`),
			want: "invalid week_type",
		},
		{
			name:      "broken overrides yaml",
			master:    validMaster,
			overrides: []byte("overrides: [\n"),
			want:      "invalid YAML",
		},
		{
			name:   "unknown override group",
			master: validMaster,
			overrides: []byte(`
overrides:
  - faculty: "ffit"
    group: "НЕТ-99"
    day: "monday"
    pair: 3
    action: "cancel"
`),
			want: "unknown group",
		},
	}

	engine := &Engine{Store: store}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := engine.CompileBytes(tt.master, tt.overrides)
			if err == nil {
				t.Fatal("expected validation error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error %q does not contain %q", err.Error(), tt.want)
			}
			got, readErr := os.ReadFile(working)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if string(got) != string(original) {
				t.Fatalf("working file was overwritten: %s", got)
			}
		})
	}
}

func TestValidateMasterRequiresSlugAndGroup(t *testing.T) {
	master, node, err := DecodeMaster([]byte(`
faculties:
  - slug: ""
    name: "ФФиИТ"
    groups:
      - course: 1
        name: ""
        days: {}
`), "master.yaml")
	if err != nil {
		t.Fatal(err)
	}
	errs := ValidateMaster(master, node, "master.yaml")
	if len(errs) == 0 {
		t.Fatal("expected validation errors")
	}
	joined := errs.Error()
	if !strings.Contains(joined, "slug") {
		t.Fatalf("missing slug error: %s", joined)
	}
}

func TestCompileSuccessWritesSplitAndSnapshot(t *testing.T) {
	dir := t.TempDir()
	store := repo.NewStore(dir)
	if err := store.OpenDB(); err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	master := []byte(`
semester: "2026-2027-1"
faculties:
  - slug: "ffit"
    name: "Факультет физики и ИТ"
    short_name: "ФФиИТ"
    groups:
      - course: 1
        name: "ПФ-11"
        days:
          monday:
            - pair: 3
              time: "12:40-14:15"
              week_type: "all"
              subgroup: 0
              subject: "Основы программирования"
              type: "лк"
              teacher: "Руденков А.С."
              room: "4-1"
`)
	engine := &Engine{Store: store, Bus: &MemoryBus{}}
	res, err := engine.CompileBytes(master, []byte("overrides: []\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Initial {
		t.Fatal("first compile should initialize snapshot")
	}
	path := filepath.Join(dir, "schedules", "ffit", "pf-11.yaml")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("split file missing: %v", err)
	}
	if _, err := os.Stat(path + ".tmp"); err == nil {
		t.Fatal("tmp file left behind")
	}
	if _, err := os.Stat(filepath.Join(dir, "schedules", "index.yaml")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "state", "last_snapshot.yaml")); err != nil {
		t.Fatal(err)
	}

	moved := []byte(`
semester: "2026-2027-1"
faculties:
  - slug: "ffit"
    name: "Факультет физики и ИТ"
    short_name: "ФФиИТ"
    groups:
      - course: 1
        name: "ПФ-11"
        days:
          monday:
            - pair: 3
              time: "12:40-14:15"
              week_type: "all"
              subgroup: 0
              subject: "Основы программирования"
              type: "лк"
              teacher: "Руденков А.С."
              room: "4-30"
`)
	bus := &MemoryBus{}
	engine.Bus = bus
	res, err = engine.CompileBytes(moved, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Initial {
		t.Fatal("second compile should diff")
	}
	if len(bus.Events) != 1 || bus.Events[0].Kind != schedule.ChangeChanged {
		t.Fatalf("events=%+v", bus.Events)
	}
}
