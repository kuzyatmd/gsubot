package main

import (
	"log/slog"
	"net/http"
	"os"

	"gsubot/api"
)

func main() {
	initLogger()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := initMux()

	slog.Info("Minimal stub backend started", "port", port)

	startMux(mux, port)
}

func initLogger() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
}

func initMux() *http.ServeMux {
	mux := http.NewServeMux()

	// Register routes
	mux.HandleFunc("GET /health", api.Healthcheck)
	mux.HandleFunc("GET /api/meta", api.GetMeta)
	mux.HandleFunc("GET /api/schedule", api.GetSchedule)

	return mux
}

func startMux(mux *http.ServeMux, port string) {
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		slog.Error("Server failed", "error", err)
		os.Exit(1)
	}
}
