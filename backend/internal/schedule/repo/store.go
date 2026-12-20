package repo

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gsubot/internal/schedule"
)

// Store keeps compiled YAML on disk, a SQLite copy, and a memory cache for API reads.
type Store struct {
	paths Paths
	db    *DB

	mu     sync.RWMutex
	index  schedule.Index
	groups map[string]schedule.GroupSchedule
}

func NewStore(storageDir string) *Store {
	return &Store{
		paths:  NewPaths(storageDir),
		groups: map[string]schedule.GroupSchedule{},
	}
}

func (s *Store) Paths() Paths { return s.paths }

func (s *Store) OpenDB() error {
	db, err := OpenDB(s.paths.DB())
	if err != nil {
		return err
	}
	s.db = db
	return nil
}

func (s *Store) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

func cacheKey(faculty, group string) string {
	return schedule.Slug(faculty) + "/" + schedule.Slug(group)
}

// Load reads split YAML files; if they are missing, falls back to SQLite.
func (s *Store) Load() error {
	idx, groups, err := s.loadYAML()
	if err != nil {
		return err
	}
	if len(groups) == 0 && s.db != nil {
		dbIndex, dbGroups, dbErr := s.db.LoadAll()
		if dbErr != nil {
			return dbErr
		}
		if len(dbGroups) > 0 {
			idx = dbIndex
			groups = map[string]schedule.GroupSchedule{}
			for _, g := range dbGroups {
				groups[g.FacultySlug+"/"+schedule.Slug(g.Group)] = g
			}
		}
	}
	s.mu.Lock()
	s.index = idx
	s.groups = groups
	s.mu.Unlock()
	return nil
}

func (s *Store) loadYAML() (schedule.Index, map[string]schedule.GroupSchedule, error) {
	groups := map[string]schedule.GroupSchedule{}
	idx, err := ReadIndex(s.paths.Index())
	if err != nil {
		if os.IsNotExist(err) {
			return schedule.Index{Groups: map[string][]schedule.GroupIndex{}}, groups, nil
		}
		return schedule.Index{}, nil, err
	}
	for faculty, list := range idx.Groups {
		for _, g := range list {
			path := s.paths.GroupFile(faculty, g.Slug)
			item, err := ReadGroup(path)
			if err != nil {
				continue
			}
			groups[faculty+"/"+g.Slug] = item
		}
	}
	return idx, groups, nil
}

func (s *Store) Empty() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.index.Faculties) == 0
}

func (s *Store) UpdatedAt() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, err := time.Parse(time.RFC3339, s.index.UpdatedAt)
	if err != nil {
		return time.Time{}
	}
	return t
}

func (s *Store) Faculties() []schedule.FacultyAPI {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]schedule.FacultyAPI, 0, len(s.index.Faculties))
	for _, f := range s.index.Faculties {
		courses := append([]int(nil), f.Courses...)
		out = append(out, schedule.FacultyAPI{Slug: f.Slug, Name: f.Name, Courses: courses})
	}
	return out
}

func (s *Store) Groups(faculty string, course int) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	slug := schedule.Slug(faculty)
	var out []string
	for _, g := range s.index.Groups[slug] {
		if course == 0 || g.Course == course {
			out = append(out, g.Name)
		}
	}
	return out
}

func (s *Store) Schedule(faculty, group string) (schedule.GroupSchedule, bool) {
	s.mu.RLock()
	key := cacheKey(faculty, group)
	if sched, ok := s.groups[key]; ok {
		cloned := cloneSchedule(sched)
		s.mu.RUnlock()
		return filterCanceled(cloned), true
	}
	for _, sched := range s.groups {
		if strings.EqualFold(sched.FacultySlug, faculty) && (sched.Group == group || schedule.Slug(sched.Group) == schedule.Slug(group)) {
			cloned := cloneSchedule(sched)
			s.mu.RUnlock()
			return filterCanceled(cloned), true
		}
	}
	s.mu.RUnlock()

	if item, ok := s.readSplitFile(faculty, group); ok {
		return filterCanceled(item), true
	}
	if s.db != nil {
		item, ok, err := s.db.Get(schedule.Slug(faculty), group)
		if err == nil && ok {
			return filterCanceled(item), true
		}
	}
	return schedule.GroupSchedule{}, false
}

func (s *Store) readSplitFile(faculty, group string) (schedule.GroupSchedule, bool) {
	path := s.paths.GroupFile(schedule.Slug(faculty), schedule.Slug(group))
	item, err := ReadGroup(path)
	if err != nil {
		return schedule.GroupSchedule{}, false
	}
	return item, true
}

func cloneSchedule(in schedule.GroupSchedule) schedule.GroupSchedule {
	out := in
	out.Days = schedule.Days{}
	for _, day := range schedule.ValidDays {
		lessons := in.Days.Get(day)
		if len(lessons) == 0 {
			continue
		}
		cp := make([]schedule.Lesson, len(lessons))
		copy(cp, lessons)
		out.Days.Set(day, cp)
	}
	return out
}

func filterCanceled(in schedule.GroupSchedule) schedule.GroupSchedule {
	out := in
	out.Days = schedule.Days{}
	for _, day := range schedule.ValidDays {
		var kept []schedule.Lesson
		for _, lesson := range in.Days.Get(day) {
			if lesson.Canceled {
				continue
			}
			kept = append(kept, lesson)
		}
		if len(kept) > 0 {
			out.Days.Set(day, kept)
		}
	}
	return out
}

// WriteCompiled atomically writes split files, index, snapshot and DB rows.
func (s *Store) WriteCompiled(index schedule.Index, groups []schedule.GroupSchedule, snap schedule.Snapshot) error {
	if err := os.MkdirAll(s.paths.SchedulesDir(), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(s.paths.StateDir(), 0o755); err != nil {
		return err
	}

	keep := map[string]struct{}{}
	cache := map[string]schedule.GroupSchedule{}
	for _, item := range groups {
		groupSlug := schedule.Slug(item.Group)
		dir := filepath.Join(s.paths.SchedulesDir(), item.FacultySlug)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		path := s.paths.GroupFile(item.FacultySlug, groupSlug)
		if err := WriteYAMLAtomic(path, item); err != nil {
			return err
		}
		keep[path] = struct{}{}
		cache[item.FacultySlug+"/"+groupSlug] = cloneSchedule(item)
	}
	if err := removeStaleGroupFiles(s.paths.SchedulesDir(), keep); err != nil {
		return err
	}
	if err := WriteYAMLAtomic(s.paths.Index(), index); err != nil {
		return err
	}
	if s.db != nil {
		if err := s.db.Upsert(index, groups); err != nil {
			return fmt.Errorf("db upsert: %w", err)
		}
	}
	if err := WriteYAMLAtomic(s.paths.Snapshot(), snap); err != nil {
		return err
	}

	s.mu.Lock()
	s.index = index
	s.groups = cache
	s.mu.Unlock()
	return nil
}

func removeStaleGroupFiles(root string, keep map[string]struct{}) error {
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, fac := range entries {
		if !fac.IsDir() {
			continue
		}
		dir := filepath.Join(root, fac.Name())
		files, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, f := range files {
			if f.IsDir() || !strings.HasSuffix(f.Name(), ".yaml") {
				continue
			}
			path := filepath.Join(dir, f.Name())
			if _, ok := keep[path]; !ok {
				_ = os.Remove(path)
			}
		}
	}
	return nil
}

// Replace is kept for tests that seed the store with group schedules.
func (s *Store) Replace(items []schedule.GroupSchedule) error {
	now := time.Now().UTC().Format(time.RFC3339)
	master := schedule.Master{UpdatedAt: now}
	byFac := map[string]*schedule.Faculty{}
	order := []string{}
	for _, item := range items {
		slug := item.FacultySlug
		if slug == "" {
			slug = schedule.Slug(item.Faculty)
		}
		fac, ok := byFac[slug]
		if !ok {
			info := schedule.LookupFaculty(item.Faculty, slug)
			fac = &schedule.Faculty{Slug: slug, Name: item.Faculty, ShortName: info.Short}
			if fac.Name == "" {
				fac.Name = info.Full
			}
			byFac[slug] = fac
			order = append(order, slug)
		}
		fac.Groups = append(fac.Groups, schedule.Group{
			Course: item.Course,
			Name:   item.Group,
			Days:   item.Days.Map(),
		})
	}
	for _, slug := range order {
		master.Faculties = append(master.Faculties, *byFac[slug])
	}
	split := splitForReplace(master, now)
	return s.WriteCompiled(split.index, split.groups, split.snap)
}

type replaceSplit struct {
	index  schedule.Index
	groups []schedule.GroupSchedule
	snap   schedule.Snapshot
}

func splitForReplace(master schedule.Master, now string) replaceSplit {
	index := schedule.Index{UpdatedAt: now, Groups: map[string][]schedule.GroupIndex{}}
	var groups []schedule.GroupSchedule
	var snap schedule.Snapshot
	snap.UpdatedAt = now
	for _, fac := range master.Faculties {
		meta := schedule.FacultyIndex{Slug: fac.Slug, Name: fac.ShortName, Full: fac.Name}
		if meta.Name == "" {
			meta.Name = fac.Name
		}
		for _, g := range fac.Groups {
			item := schedule.GroupSchedule{
				Faculty:     fac.Name,
				FacultySlug: fac.Slug,
				Course:      g.Course,
				Group:       g.Name,
				UpdatedAt:   now,
				Days:        schedule.DaysFromMap(g.Days),
			}
			groups = append(groups, item)
			index.Groups[fac.Slug] = append(index.Groups[fac.Slug], schedule.GroupIndex{
				Name: g.Name, Slug: schedule.Slug(g.Name), Course: g.Course,
			})
			if g.Course > 0 && !containsInt(meta.Courses, g.Course) {
				meta.Courses = append(meta.Courses, g.Course)
			}
			for day, lessons := range g.Days {
				for _, lesson := range lessons {
					snap.Lessons = append(snap.Lessons, schedule.SnapshotItem{
						Faculty: fac.Slug, Group: g.Name, Day: day, Lesson: lesson,
					})
				}
			}
		}
		index.Faculties = append(index.Faculties, meta)
	}
	return replaceSplit{index: index, groups: groups, snap: snap}
}

func containsInt(xs []int, n int) bool {
	for _, x := range xs {
		if x == n {
			return true
		}
	}
	return false
}
