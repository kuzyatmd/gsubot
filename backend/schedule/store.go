package schedule

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// Store keeps YAML schedules on disk and a memory cache for API reads.
type Store struct {
	root string

	mu     sync.RWMutex
	index  Index
	groups map[string]GroupSchedule // key: facultySlug + "/" + groupSlug
}

func NewStore(storageDir string) *Store {
	return &Store{
		root:   filepath.Join(storageDir, "schedules"),
		groups: map[string]GroupSchedule{},
	}
}

func (s *Store) Root() string { return s.root }

func cacheKey(faculty, group string) string {
	return Slug(faculty) + "/" + Slug(group)
}

// Load reads index.yaml and group files into memory.
func (s *Store) Load() error {
	indexPath := filepath.Join(s.root, "index.yaml")
	data, err := os.ReadFile(indexPath)
	if err != nil {
		if os.IsNotExist(err) {
			s.mu.Lock()
			s.index = Index{Groups: map[string][]GroupIndex{}}
			s.groups = map[string]GroupSchedule{}
			s.mu.Unlock()
			return nil
		}
		return err
	}
	var idx Index
	if err := yaml.Unmarshal(data, &idx); err != nil {
		return fmt.Errorf("parse index.yaml: %w", err)
	}
	if idx.Groups == nil {
		idx.Groups = map[string][]GroupIndex{}
	}

	groups := map[string]GroupSchedule{}
	for faculty, list := range idx.Groups {
		for _, g := range list {
			path := filepath.Join(s.root, faculty, g.Slug+".yaml")
			raw, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			var sched GroupSchedule
			if err := yaml.Unmarshal(raw, &sched); err != nil {
				continue
			}
			groups[faculty+"/"+g.Slug] = sched
		}
	}

	s.mu.Lock()
	s.index = idx
	s.groups = groups
	s.mu.Unlock()
	return nil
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

func (s *Store) Faculties() []FacultyAPI {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]FacultyAPI, 0, len(s.index.Faculties))
	for _, f := range s.index.Faculties {
		courses := append([]int(nil), f.Courses...)
		out = append(out, FacultyAPI{Slug: f.Slug, Name: f.Name, Courses: courses})
	}
	return out
}

func (s *Store) Groups(faculty string, course int) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	slug := Slug(faculty)
	var out []string
	for _, g := range s.index.Groups[slug] {
		if course == 0 || g.Course == course {
			out = append(out, g.Name)
		}
	}
	return out
}

func (s *Store) Schedule(faculty, group string) (GroupSchedule, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	key := cacheKey(faculty, group)
	if sched, ok := s.groups[key]; ok {
		return sched, true
	}
	// Allow lookup by original faculty slug stored in YAML.
	for _, sched := range s.groups {
		if strings.EqualFold(sched.FacultySlug, faculty) && (sched.Group == group || Slug(sched.Group) == Slug(group)) {
			return sched, true
		}
	}
	return GroupSchedule{}, false
}

// Replace writes all group YAML files and the index atomically, then refreshes the cache.
func (s *Store) Replace(items []GroupSchedule) error {
	if err := os.MkdirAll(s.root, 0o755); err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	index := Index{
		UpdatedAt: now,
		Groups:    map[string][]GroupIndex{},
	}
	facultyMeta := map[string]FacultyIndex{}
	cache := map[string]GroupSchedule{}

	for i := range items {
		item := items[i]
		if item.FacultySlug == "" {
			item.FacultySlug = Slug(item.Faculty)
		}
		item.UpdatedAt = now
		groupSlug := Slug(item.Group)
		dir := filepath.Join(s.root, item.FacultySlug)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		path := filepath.Join(dir, groupSlug+".yaml")
		if err := writeYAMLAtomic(path, item); err != nil {
			return err
		}
		cache[item.FacultySlug+"/"+groupSlug] = item
		index.Groups[item.FacultySlug] = append(index.Groups[item.FacultySlug], GroupIndex{
			Name:   item.Group,
			Slug:   groupSlug,
			Course: item.Course,
		})
		meta := facultyMeta[item.FacultySlug]
		info := lookupFaculty(item.Faculty, item.FacultySlug)
		meta.Slug = item.FacultySlug
		meta.Name = info.Short
		meta.Full = item.Faculty
		if item.Course > 0 && !containsInt(meta.Courses, item.Course) {
			meta.Courses = append(meta.Courses, item.Course)
		}
		facultyMeta[item.FacultySlug] = meta
	}

	for slug, meta := range facultyMeta {
		sort.Ints(meta.Courses)
		groups := index.Groups[slug]
		sort.Slice(groups, func(i, j int) bool {
			if groups[i].Course != groups[j].Course {
				return groups[i].Course < groups[j].Course
			}
			return groups[i].Name < groups[j].Name
		})
		index.Groups[slug] = groups
		index.Faculties = append(index.Faculties, meta)
	}
	sort.Slice(index.Faculties, func(i, j int) bool {
		return index.Faculties[i].Slug < index.Faculties[j].Slug
	})

	if err := writeYAMLAtomic(filepath.Join(s.root, "index.yaml"), index); err != nil {
		return err
	}

	s.mu.Lock()
	s.index = index
	s.groups = cache
	s.mu.Unlock()
	return nil
}

func containsInt(xs []int, n int) bool {
	for _, x := range xs {
		if x == n {
			return true
		}
	}
	return false
}

func writeYAMLAtomic(path string, v any) error {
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
