package sync

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"gsubot/internal/schedule/parser"
	"gsubot/internal/schedule/repo"
)

func TestSyncSkipsBrokenFileAndBuildsMaster(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input")
	if err := os.MkdirAll(input, 0o755); err != nil {
		t.Fatal(err)
	}
	good := filepath.Join(input, "fmtp.xlsx")
	if err := writeFixtureWorkbook(good); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(input, "broken.xlsx"), []byte("nope"), 0o644); err != nil {
		t.Fatal(err)
	}

	store := repo.NewStore(dir)
	if err := store.OpenDB(); err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	syncer := NewSyncer(store, dir, slog.Default())
	syncer.InputDir = input
	syncer.Sources = nil
	t.Setenv("SCHEDULE_FETCH", "false")
	t.Setenv("SCHEDULE_PARSE", "true")
	if err := syncer.Run(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "raw", "master.yaml")); err != nil {
		t.Fatalf("master.yaml missing: %v", err)
	}
	if _, ok := store.Schedule("fmtp", "ПО-21"); !ok {
		t.Fatal("expected parsed group after skipping broken file")
	}
}

func TestParseWorkbookToMaster(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "fmtp.xlsx")
	if err := writeFixtureWorkbook(path); err != nil {
		t.Fatal(err)
	}
	groups, err := parser.ParseFile(path, "fmtp", slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	master := parser.GroupsToMaster(groups, "2026-2027-1", time.Date(2026, 12, 20, 18, 0, 0, 0, time.UTC))
	if len(master.Faculties) != 1 || master.Faculties[0].Slug != "fmtp" {
		t.Fatalf("master=%+v", master)
	}
	found := false
	for _, g := range master.Faculties[0].Groups {
		if g.Name == "ПО-21" {
			found = true
			if len(g.Days["monday"]) == 0 {
				t.Fatal("monday empty in master")
			}
		}
	}
	if !found {
		t.Fatal("ПО-21 missing from master")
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

	_ = f.SetCellValue(sheet, "B4", 0.375)
	_ = f.SetCellValue(sheet, "C4", "Алгоритмы и структуры данных\n4-205\nИванов И.И.")
	_ = f.MergeCell(sheet, "C4", "D5")
	_ = f.SetCellValue(sheet, "E4", "Физическая культура")
	_ = f.MergeCell(sheet, "E4", "F5")

	_ = f.SetCellValue(sheet, "B6", 0.4479166666666667)
	_ = f.SetCellValue(sheet, "C6", "Базы данных | 3-3 | Кузьменков Д.С.")
	_ = f.MergeCell(sheet, "C6", "D6")
	_ = f.SetCellValue(sheet, "C7", "Операционные системы | 3-1 | Чагочкин А.А.")
	_ = f.MergeCell(sheet, "C7", "D7")

	_ = f.SetCellValue(sheet, "B8", 0.5277777777777778)

	return f.SaveAs(path)
}
