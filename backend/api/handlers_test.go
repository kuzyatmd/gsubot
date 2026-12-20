package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gsubot/internal/schedule"
	"gsubot/internal/schedule/repo"
)

func TestHandlers(t *testing.T) {
	dir := t.TempDir()
	store := repo.NewStore(dir)
	item := schedule.GroupSchedule{
		Faculty:     "Факультет математики и технологий программирования",
		FacultySlug: "fmtp",
		Course:      2,
		Group:       "ПО-21",
		UpdatedAt:   "2026-12-20T16:00:00Z",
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

	srv := &Server{Store: store, Token: "secret"}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", srv.Health)
	mux.HandleFunc("GET /api/v1/faculties", srv.Faculties)
	mux.HandleFunc("GET /api/v1/groups", srv.Groups)
	mux.HandleFunc("GET /api/v1/schedule", srv.Schedule)
	mux.HandleFunc("POST /api/v1/internal/update", srv.Update)
	mux.HandleFunc("POST /api/v1/admin/sync", srv.Sync)

	t.Run("health", func(t *testing.T) {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
	})

	t.Run("faculties", func(t *testing.T) {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/faculties", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
		var got []schedule.FacultyAPI
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].Slug != "fmtp" || got[0].Name != "ФМиТП" {
			t.Fatalf("got=%+v", got)
		}
		if len(got[0].Courses) != 1 || got[0].Courses[0] != 2 {
			t.Fatalf("courses=%v", got[0].Courses)
		}
	})

	t.Run("groups", func(t *testing.T) {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/groups?faculty=fmtp&course=2", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
		var got []string
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0] != "ПО-21" {
			t.Fatalf("got=%v", got)
		}
	})

	t.Run("schedule", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/schedule?faculty=fmtp&group=ПО-21", nil)
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
		var got schedule.GroupSchedule
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Group != "ПО-21" || len(got.Days.Monday) != 1 {
			t.Fatalf("got=%+v", got)
		}
	})

	t.Run("schedule missing", func(t *testing.T) {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/schedule?faculty=fmtp&group=НЕТ-99", nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status=%d", rec.Code)
		}
		var got map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got["error"] != "schedule not found" {
			t.Fatalf("got=%v", got)
		}
	})

	t.Run("update forbidden", func(t *testing.T) {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/internal/update", nil))
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status=%d", rec.Code)
		}
	})

	t.Run("admin sync forbidden", func(t *testing.T) {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/admin/sync", nil))
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status=%d", rec.Code)
		}
	})
}
