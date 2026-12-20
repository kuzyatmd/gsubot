package api

import (
	"net/http"
	"strconv"
	"strings"

	"gsubot/schedule"
)

// Server serves normalized schedule data from the YAML store.
type Server struct {
	Store   *schedule.Store
	Updater *schedule.Updater
	Token   string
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
	if s.Token == "" || !authorized(r, s.Token) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden"})
		return
	}
	if err := s.Updater.Run(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "update failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func authorized(r *http.Request, token string) bool {
	if r.Header.Get("X-Update-Token") == token {
		return true
	}
	auth := r.Header.Get("Authorization")
	return strings.TrimPrefix(auth, "Bearer ") == token && strings.HasPrefix(auth, "Bearer ")
}
