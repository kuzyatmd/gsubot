package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()

	// 1. Healthcheck для Docker и Nginx
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// 2. Заглушка метаданных (факультеты, курсы, группы)
	mux.HandleFunc("GET /api/meta", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"currentWeek": "above",
			"faculties": []map[string]any{
				{
					"key":   "math",
					"name":  "Факультет математики и ТП",
					"short": "Матфак",
					"courses": map[string][]string{
						"1 курс": {"ИТП-11", "ПИ-11", "ПМ-11"},
						"2 курс": {"ИТП-21", "ПИ-21"},
					},
				},
			},
		})
	})

	// 3. Заглушка расписания на день
	mux.HandleFunc("GET /api/schedule", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"lessons": []map[string]any{
				{
					"pair_number": 3,
					"time":        "12:40 – 14:15",
					"subject":     "Белорусский язык (профессиональная лексика)",
					"room":        "к.3, ауд. 237",
					"teacher":     "Федорова Е.Н",
					"subgroup":    0,
					"week":        "above",
				},
				{
					"pair_number": 4,
					"time":        "14:35 – 16:10",
					"subject":     "Иностранный язык",
					"room":        "4-11",
					"teacher":     "Чернякова Е.А",
					"subgroup":    0,
					"week":        "above",
				},
			},
		})
	})

	slog.Info("Minimal stub backend started", "port", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		slog.Error("Server failed", "error", err)
		os.Exit(1)
	}
}
