package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"gsubot/api"
	"gsubot/schedule"
)

func main() {
	initLogger()

	updateFlag := flag.Bool("update", false, "force schedule parsing before serving")
	onceFlag := flag.Bool("once", false, "parse schedules and exit")
	flag.Parse()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	storageDir := resolveStorageDir()
	store := schedule.NewStore(storageDir)
	if err := store.Load(); err != nil {
		slog.Error("failed to load schedule storage", "error", err)
	}

	updater := schedule.NewUpdater(store, storageDir, slog.Default())
	if *onceFlag || *updateFlag || updater.NeedsUpdate() {
		slog.Info("starting schedule update", "storage", storageDir)
		if err := updater.Run(); err != nil {
			slog.Error("schedule update failed", "error", err)
			if *onceFlag {
				os.Exit(1)
			}
		}
	}
	if *onceFlag {
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	schedule.StartScheduler(ctx, updater, schedule.ParseUpdateInterval(), slog.Default())

	srv := &api.Server{
		Store:   store,
		Updater: updater,
		Token:   os.Getenv("SCHEDULE_UPDATE_TOKEN"),
	}
	mux := initMux(srv)

	httpServer := &http.Server{Addr: ":" + port, Handler: mux}
	go func() {
		<-ctx.Done()
		_ = httpServer.Shutdown(context.Background())
	}()

	slog.Info("backend started", "port", port, "storage", storageDir)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("Server failed", "error", err)
		os.Exit(1)
	}
}

func initLogger() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
}

func initMux(srv *api.Server) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", api.Healthcheck)
	mux.HandleFunc("GET /api/v1/health", srv.Health)
	mux.HandleFunc("GET /api/v1/faculties", srv.Faculties)
	mux.HandleFunc("GET /api/v1/groups", srv.Groups)
	mux.HandleFunc("GET /api/v1/schedule", srv.Schedule)
	mux.HandleFunc("POST /api/v1/internal/update", srv.Update)
	return mux
}

func resolveStorageDir() string {
	if v := os.Getenv("STORAGE_DIR"); v != "" {
		return v
	}
	if _, err := os.Stat("/app/storage"); err == nil {
		return "/app/storage"
	}
	if _, err := os.Stat("storage"); err == nil {
		return "storage"
	}
	if _, err := os.Stat("../storage"); err == nil {
		return "../storage"
	}
	return filepath.Clean("storage")
}
