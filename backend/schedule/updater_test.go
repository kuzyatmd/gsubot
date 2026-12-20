package schedule

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"
)

func TestUpdaterSkipsBrokenFile(t *testing.T) {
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

	store := NewStore(dir)
	updater := &Updater{
		Store:    store,
		InputDir: input,
		Sources:  nil,
		Log:      slog.Default(),
	}
	t.Setenv("SCHEDULE_FETCH", "false")
	if err := updater.Run(); err != nil {
		t.Fatal(err)
	}
	if _, ok := store.Schedule("fmtp", "ПО-21"); !ok {
		t.Fatal("expected parsed group after skipping broken file")
	}
}
