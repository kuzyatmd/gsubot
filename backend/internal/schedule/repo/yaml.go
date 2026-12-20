package repo

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"gsubot/internal/schedule"
)

// Paths describes the on-disk layout under storage/.
type Paths struct {
	Root string
}

func NewPaths(storageDir string) Paths {
	return Paths{Root: storageDir}
}

func (p Paths) RawDir() string       { return filepath.Join(p.Root, "raw") }
func (p Paths) Master() string       { return filepath.Join(p.RawDir(), "master.yaml") }
func (p Paths) Overrides() string    { return filepath.Join(p.RawDir(), "overrides.yaml") }
func (p Paths) SchedulesDir() string { return filepath.Join(p.Root, "schedules") }
func (p Paths) Index() string        { return filepath.Join(p.SchedulesDir(), "index.yaml") }
func (p Paths) StateDir() string     { return filepath.Join(p.Root, "state") }
func (p Paths) Snapshot() string     { return filepath.Join(p.StateDir(), "last_snapshot.yaml") }
func (p Paths) DB() string           { return filepath.Join(p.StateDir(), "schedule.db") }
func (p Paths) GroupFile(facultySlug, groupSlug string) string {
	return filepath.Join(p.SchedulesDir(), facultySlug, groupSlug+".yaml")
}

func ReadFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func ReadMaster(path string) (schedule.Master, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return schedule.Master{}, err
	}
	var master schedule.Master
	if err := yaml.Unmarshal(data, &master); err != nil {
		return schedule.Master{}, fmt.Errorf("parse %s: %w", path, err)
	}
	return master, nil
}

func ReadOverrides(path string) (schedule.OverridesFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return schedule.OverridesFile{Overrides: []schedule.Override{}}, nil
		}
		return schedule.OverridesFile{}, err
	}
	var ov schedule.OverridesFile
	if err := yaml.Unmarshal(data, &ov); err != nil {
		return schedule.OverridesFile{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if ov.Overrides == nil {
		ov.Overrides = []schedule.Override{}
	}
	return ov, nil
}

func ReadSnapshot(path string) (schedule.Snapshot, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return schedule.Snapshot{}, false, nil
		}
		return schedule.Snapshot{}, false, err
	}
	var snap schedule.Snapshot
	if err := yaml.Unmarshal(data, &snap); err != nil {
		return schedule.Snapshot{}, false, fmt.Errorf("parse %s: %w", path, err)
	}
	return snap, true, nil
}

func ReadIndex(path string) (schedule.Index, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return schedule.Index{}, err
	}
	var idx schedule.Index
	if err := yaml.Unmarshal(data, &idx); err != nil {
		return schedule.Index{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if idx.Groups == nil {
		idx.Groups = map[string][]schedule.GroupIndex{}
	}
	return idx, nil
}

func ReadGroup(path string) (schedule.GroupSchedule, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return schedule.GroupSchedule{}, err
	}
	var item schedule.GroupSchedule
	if err := yaml.Unmarshal(data, &item); err != nil {
		return schedule.GroupSchedule{}, fmt.Errorf("parse %s: %w", path, err)
	}
	return item, nil
}

func WriteYAMLAtomic(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := yaml.Marshal(v)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func WriteBytesAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
