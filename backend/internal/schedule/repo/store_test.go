package repo

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"gsubot/internal/schedule"
)

func TestStoreAtomicReplaceAndLookup(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)
	item := schedule.GroupSchedule{
		Faculty:     "Факультет математики и технологий программирования",
		FacultySlug: "fmtp",
		Course:      2,
		Group:       "ПО-21",
		Days: schedule.Days{
			Monday: []schedule.Lesson{{
				Pair: 1, Time: "09:00-10:35", WeekType: "all",
				Subject: "Алгоритмы и структуры данных", Type: "лк",
				Teacher: "Иванов И.И.", Room: "4-205",
			}},
		},
	}
	if err := store.Replace([]schedule.GroupSchedule{item}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "schedules", "fmtp", "po-21.yaml")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("yaml not written: %v", err)
	}
	if _, err := os.Stat(path + ".tmp"); err == nil {
		t.Fatal("temporary yaml file was left behind")
	}

	loaded := NewStore(dir)
	if err := loaded.Load(); err != nil {
		t.Fatal(err)
	}
	faculties := loaded.Faculties()
	if len(faculties) != 1 || faculties[0].Slug != "fmtp" {
		t.Fatalf("faculties=%+v", faculties)
	}
	groups := loaded.Groups("fmtp", 2)
	if len(groups) != 1 || groups[0] != "ПО-21" {
		t.Fatalf("groups=%v", groups)
	}
	got, ok := loaded.Schedule("fmtp", "ПО-21")
	if !ok || got.Group != "ПО-21" || len(got.Days.Monday) != 1 {
		t.Fatalf("schedule=%+v ok=%v", got, ok)
	}
}

func TestStoreDBFallback(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)
	if err := store.OpenDB(); err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	item := schedule.GroupSchedule{
		Faculty:     "Факультет математики и технологий программирования",
		FacultySlug: "fmtp",
		Course:      2,
		Group:       "ПО-21",
		Days: schedule.Days{
			Monday: []schedule.Lesson{{Pair: 1, WeekType: "all", Subject: "Матан"}},
		},
	}
	if err := store.Replace([]schedule.GroupSchedule{item}); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(dir, "schedules")); err != nil {
		t.Fatal(err)
	}
	loaded := NewStore(dir)
	if err := loaded.OpenDB(); err != nil {
		t.Fatal(err)
	}
	defer loaded.Close()
	if err := loaded.Load(); err != nil {
		t.Fatal(err)
	}
	got, ok := loaded.Schedule("fmtp", "ПО-21")
	if !ok || got.Group != "ПО-21" {
		t.Fatalf("db fallback failed: %+v ok=%v", got, ok)
	}
}

func TestStoreConcurrentReadWrite(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)
	base := schedule.GroupSchedule{
		Faculty:     "Факультет математики и технологий программирования",
		FacultySlug: "fmtp",
		Course:      2,
		Group:       "ПО-21",
		Days: schedule.Days{
			Monday: []schedule.Lesson{{Pair: 1, Time: "09:00-10:35", WeekType: "all", Subject: "Матан"}},
		},
	}
	if err := store.Replace([]schedule.GroupSchedule{base}); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	errCh := make(chan error, 8)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				if _, ok := store.Schedule("fmtp", "ПО-21"); !ok {
					errCh <- errString("schedule disappeared during concurrent read")
					return
				}
				_ = store.Faculties()
				_ = store.Groups("fmtp", 2)
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for j := 0; j < 20; j++ {
			item := base
			monday := append([]schedule.Lesson(nil), base.Days.Monday...)
			monday[0].Subject = "Матан"
			item.Days.Monday = monday
			if err := store.Replace([]schedule.GroupSchedule{item}); err != nil {
				errCh <- err
				return
			}
		}
	}()
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Fatal(err)
		}
	}
}

type errString string

func (e errString) Error() string { return string(e) }
