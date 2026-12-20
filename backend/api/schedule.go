package api

import (
	"net/http"
	"strconv"
	"strings"

	"gsubot/internal/schedule/repo"
	schedsync "gsubot/internal/schedule/sync"
)

// Server serves normalized schedule data from the YAML/DB store.
type Server struct {
	Store  *repo.Store
	Syncer *schedsync.Syncer
	Token  string
}

func (s *Server) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) Faculties(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Store.Faculties())
}

func (s *Server) Groups(w http.ResponseWriter, r *http.Request) {
	faculty := strings.TrimSpace(r.URL.Query().Get("faculty"))
	courseRaw := strings.TrimSpace(r.URL.Query().Get("course"))
	if faculty == "" || courseRaw == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "faculty and course are required"})
		return
	}
	course, err := strconv.Atoi(courseRaw)
	if err != nil || course <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid course"})
		return
	}
	groups := s.Store.Groups(faculty, course)
	if groups == nil {
		groups = []string{}
	}
	writeJSON(w, http.StatusOK, groups)
}

func (s *Server) Schedule(w http.ResponseWriter, r *http.Request) {
	faculty := strings.TrimSpace(r.URL.Query().Get("faculty"))
	group := strings.TrimSpace(r.URL.Query().Get("group"))
	if faculty == "" || group == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "faculty and group are required"})
		return
	}
	sched, ok := s.Store.Schedule(faculty, group)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "schedule not found"})
		return
	}
	writeJSON(w, http.StatusOK, sched)
}

func (s *Server) Update(w http.ResponseWriter, r *http.Request) {
	s.Sync(w, r)
}

func (s *Server) Sync(w http.ResponseWriter, r *http.Request) {
	if s.Token == "" || !authorized(r, s.Token) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden"})
		return
	}
	if s.Syncer == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "sync is not configured"})
		return
	}
	parseMaster := r.URL.Query().Get("parse") == "1" || r.URL.Query().Get("parse") == "true"
	result, err := s.Syncer.Sync(schedsync.Options{ParseMaster: parseMaster})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error":   "sync failed",
			"details": err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "updated",
		"groups":  len(result.Groups),
		"changes": len(result.Changes),
		"initial": result.Initial,
	})
}

func authorized(r *http.Request, token string) bool {
	if r.Header.Get("X-Update-Token") == token {
		return true
	}
	auth := r.Header.Get("Authorization")
	return strings.TrimPrefix(auth, "Bearer ") == token && strings.HasPrefix(auth, "Bearer ")
}
