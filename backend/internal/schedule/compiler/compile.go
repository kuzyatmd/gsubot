package compiler

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"gsubot/internal/schedule"
	"gsubot/internal/schedule/repo"
)

// Result is the outcome of a successful compile.
type Result struct {
	Master  schedule.Master
	Index   schedule.Index
	Groups  []schedule.GroupSchedule
	Changes []schedule.ChangeEvent
	Initial bool
}

// Engine runs validation, merge, diff and split.
type Engine struct {
	Store *repo.Store
	Bus   Bus
	Log   *slog.Logger
	Now   func() time.Time
}

func (e *Engine) log() *slog.Logger {
	if e.Log != nil {
		return e.Log
	}
	return slog.Default()
}

func (e *Engine) now() time.Time {
	if e.Now != nil {
		return e.Now()
	}
	return time.Now().UTC()
}

// CompileFiles reads master.yaml and overrides.yaml, then compiles them.
// On validation error working files are left untouched.
func (e *Engine) CompileFiles() (Result, error) {
	paths := e.Store.Paths()
	masterRaw, err := repo.ReadFile(paths.Master())
	if err != nil {
		return Result{}, fmt.Errorf("read master.yaml: %w", err)
	}
	ovRaw, err := os.ReadFile(paths.Overrides())
	if err != nil && !os.IsNotExist(err) {
		return Result{}, fmt.Errorf("read overrides.yaml: %w", err)
	}
	return e.CompileBytes(masterRaw, ovRaw)
}

// CompileBytes compiles in-memory YAML documents.
func (e *Engine) CompileBytes(masterRaw, overridesRaw []byte) (Result, error) {
	master, masterNode, err := DecodeMaster(masterRaw, "master.yaml")
	if err != nil {
		e.logValidation(err)
		return Result{}, err
	}
	overrides, ovNode, err := DecodeOverrides(overridesRaw, "overrides.yaml")
	if err != nil {
		e.logValidation(err)
		return Result{}, err
	}

	var errs schedule.ValidationErrors
	errs = append(errs, ValidateMaster(master, masterNode, "master.yaml")...)
	errs = append(errs, ValidateOverrides(master, overrides, ovNode, "overrides.yaml")...)
	if len(errs) > 0 {
		e.logValidation(errs)
		return Result{}, errs
	}

	merged, err := Merge(master, overrides.Overrides)
	if err != nil {
		return Result{}, err
	}
	now := e.now()
	merged.UpdatedAt = now.Format(time.RFC3339)

	nextSnap := SnapshotFromMaster(merged)
	nextSnap.UpdatedAt = merged.UpdatedAt

	prevSnap, hasPrev, err := repo.ReadSnapshot(e.Store.Paths().Snapshot())
	if err != nil {
		return Result{}, err
	}
	var changes []schedule.ChangeEvent
	initial := !hasPrev
	if hasPrev {
		changes = Diff(prevSnap, nextSnap)
	}

	split := Split(merged, now)
	if err := e.Store.WriteCompiled(split.Index, split.Groups, nextSnap); err != nil {
		return Result{}, err
	}
	if e.Bus != nil && !initial {
		e.Bus.Publish(changes)
	} else if e.Bus != nil && initial {
		e.log().Info("schedule snapshot initialized", "lessons", len(nextSnap.Lessons))
	}

	return Result{
		Master:  merged,
		Index:   split.Index,
		Groups:  split.Groups,
		Changes: changes,
		Initial: initial,
	}, nil
}

func (e *Engine) logValidation(err error) {
	log := e.log()
	if verrs, ok := err.(schedule.ValidationErrors); ok {
		for _, item := range verrs {
			log.Error("schedule validation failed",
				"file", item.File,
				"line", item.Line,
				"faculty", item.Faculty,
				"group", item.Group,
				"error", item.Message,
			)
		}
		return
	}
	log.Error("schedule validation failed", "error", err)
}
