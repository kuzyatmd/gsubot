package schedule

import (
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Updater downloads sources, parses workbooks and writes YAML storage.
type Updater struct {
	Store      *Store
	InputDir   string
	Sources    []Source
	Log        *slog.Logger
	StaleAfter time.Duration

	mu sync.Mutex
}

func NewUpdater(store *Store, storageDir string, log *slog.Logger) *Updater {
	if log == nil {
		log = slog.Default()
	}
	stale := 2 * time.Hour
	if v := os.Getenv("SCHEDULE_STALE_AFTER"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			stale = d
		}
	}
	input := os.Getenv("SCHEDULE_INPUT_DIR")
	if input == "" {
		input = filepath.Join(storageDir, "input")
	}
	return &Updater{
		Store:      store,
		InputDir:   input,
		Sources:    LoadSources(),
		Log:        log,
		StaleAfter: stale,
	}
}

func (u *Updater) NeedsUpdate() bool {
	if u.Store.Empty() {
		return true
	}
	updated := u.Store.UpdatedAt()
	if updated.IsZero() {
		return true
	}
	return time.Since(updated) > u.StaleAfter
}

// Run parses every available workbook. A broken file is logged and skipped.
func (u *Updater) Run() error {
	u.mu.Lock()
	defer u.mu.Unlock()

	fetchRemote := os.Getenv("SCHEDULE_FETCH")
	sources := u.Sources
	if fetchRemote == "0" || fetchRemote == "false" {
		sources = nil
	}

	refs, err := CollectWorkbooks(u.InputDir, sources, u.Log)
	if err != nil {
		u.Log.Warn("listing schedule workbooks failed", "error", err)
	}
	if len(refs) == 0 {
		u.Log.Warn("no schedule workbooks found", "input_dir", u.InputDir)
		if u.Store.Empty() {
			return err
		}
		return nil
	}

	var all []GroupSchedule
	for _, ref := range refs {
		groups, err := ParseFile(ref.Path, ref.FacultyHint, u.Log)
		if err != nil {
			u.Log.Warn("skipping broken schedule file", "file", ref.Path, "error", err)
			continue
		}
		u.Log.Info("parsed schedule file", "file", ref.Path, "groups", len(groups))
		all = append(all, groups...)
	}
	if len(all) == 0 {
		u.Log.Warn("no groups parsed from available files")
		return nil
	}
	if err := u.Store.Replace(all); err != nil {
		return err
	}
	u.Log.Info("schedule storage updated", "groups", len(all))
	return nil
}
