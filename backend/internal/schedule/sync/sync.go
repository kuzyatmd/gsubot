package sync

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"gsubot/internal/schedule"
	"gsubot/internal/schedule/compiler"
	"gsubot/internal/schedule/parser"
	"gsubot/internal/schedule/repo"
)

// Syncer downloads sources, rebuilds master.yaml when needed, then compiles.
type Syncer struct {
	Store    *repo.Store
	InputDir string
	Sources  []parser.Source
	Log      *slog.Logger
	Bus      compiler.Bus
	Engine   *compiler.Engine

	StaleAfter time.Duration
	mu         sync.Mutex
}

func NewSyncer(store *repo.Store, storageDir string, log *slog.Logger) *Syncer {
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
	bus := compiler.LogBus{Log: log}
	return &Syncer{
		Store:      store,
		InputDir:   input,
		Sources:    parser.LoadSources(),
		Log:        log,
		Bus:        bus,
		Engine:     &compiler.Engine{Store: store, Bus: bus, Log: log},
		StaleAfter: stale,
	}
}

func (s *Syncer) NeedsUpdate() bool {
	if s.Store.Empty() {
		return true
	}
	updated := s.Store.UpdatedAt()
	if updated.IsZero() {
		return true
	}
	return time.Since(updated) > s.StaleAfter
}

// Options control a sync run.
type Options struct {
	ParseMaster bool
}

// Run refreshes master.yaml if needed and compiles overrides into split files.
func (s *Syncer) Run() error {
	_, err := s.Sync(Options{})
	return err
}

func (s *Syncer) Sync(opts Options) (compiler.Result, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	paths := s.Store.Paths()
	if err := os.MkdirAll(paths.RawDir(), 0o755); err != nil {
		return compiler.Result{}, err
	}
	if _, err := os.Stat(paths.Overrides()); os.IsNotExist(err) {
		empty := schedule.OverridesFile{Overrides: []schedule.Override{}}
		if err := repo.WriteYAMLAtomic(paths.Overrides(), empty); err != nil {
			return compiler.Result{}, err
		}
	}

	parseMode := os.Getenv("SCHEDULE_PARSE")
	needParse := opts.ParseMaster || parser.MasterMissing(paths.Master())
	switch parseMode {
	case "0", "false", "manual":
		needParse = parser.MasterMissing(paths.Master())
	case "1", "true", "always":
		needParse = true
	default:
		fetch := os.Getenv("SCHEDULE_FETCH")
		if fetch != "0" && fetch != "false" {
			needParse = true
		}
	}

	if needParse {
		fetch := os.Getenv("SCHEDULE_FETCH")
		doFetch := fetch != "0" && fetch != "false"
		s.Log.Info("building master.yaml from workbooks", "input", s.InputDir, "fetch", doFetch)
		if _, err := parser.BuildMasterFromInput(s.InputDir, paths.Master(), s.Sources, doFetch, s.Log); err != nil {
			if parser.MasterMissing(paths.Master()) {
				return compiler.Result{}, err
			}
			s.Log.Warn("master rebuild failed, using existing master.yaml", "error", err)
		}
	}

	s.Log.Info("compiling schedule", "master", paths.Master())
	return s.Engine.CompileFiles()
}

// ParseUpdateInterval reads SCHEDULE_UPDATE_INTERVAL, defaulting to one hour.
func ParseUpdateInterval() time.Duration {
	raw := os.Getenv("SCHEDULE_UPDATE_INTERVAL")
	if raw == "" {
		return time.Hour
	}
	if d, err := time.ParseDuration(raw); err == nil && d > 0 {
		return d
	}
	return time.Hour
}

// StartScheduler periodically recompiles schedules until ctx is cancelled.
func StartScheduler(ctx context.Context, syncer *Syncer, interval time.Duration, log *slog.Logger) {
	if log == nil {
		log = slog.Default()
	}
	if interval <= 0 {
		interval = time.Hour
	}
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				log.Info("scheduled schedule sync started")
				if err := syncer.Run(); err != nil {
					log.Error("scheduled schedule sync failed", "error", err)
				}
			}
		}
	}()
}
