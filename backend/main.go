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
	"gsubot/internal/schedule/repo"
	schedsync "gsubot/internal/schedule/sync"
)

func main() {
	initLogger()

	if len(os.Args) > 1 && os.Args[1] == "sync" {
		os.Exit(runSync(os.Args[2:]))
	}

	updateFlag := flag.Bool("update", false, "force schedule sync before serving")
	onceFlag := flag.Bool("once", false, "sync schedules and exit")
	flag.Parse()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	storageDir := resolveStorageDir()
	store := repo.NewStore(storageDir)
	if err := store.OpenDB(); err != nil {
		slog.Error("failed to open schedule db", "error", err)
		os.Exit(1)
	}
	defer store.Close()
	if err := store.Load(); err != nil {
		slog.Error("failed to load schedule storage", "error", err)
	}

	syncer := schedsync.NewSyncer(store, storageDir, slog.Default())
	if *onceFlag || *updateFlag || syncer.NeedsUpdate() {
		slog.Info("starting schedule sync", "storage", storageDir)
		if err := syncer.Run(); err != nil {
			slog.Error("schedule sync failed", "error", err)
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
	schedsync.StartScheduler(ctx, syncer, schedsync.ParseUpdateInterval(), slog.Default())

	srv := &api.Server{
		Store:  store,
		Syncer: syncer,
		Token:  os.Getenv("SCHEDULE_UPDATE_TOKEN"),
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

func runSync(args []string) int {
	fs := flag.NewFlagSet("sync", flag.ContinueOnError)
	parseFlag := fs.Bool("parse", false, "rebuild master.yaml from xlsx workbooks")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	storageDir := resolveStorageDir()
	store := repo.NewStore(storageDir)
	if err := store.OpenDB(); err != nil {
		slog.Error("failed to open schedule db", "error", err)
		return 1
	}
	defer store.Close()
	if err := store.Load(); err != nil {
		slog.Error("failed to load schedule storage", "error", err)
	}
	syncer := schedsync.NewSyncer(store, storageDir, slog.Default())
	result, err := syncer.Sync(schedsync.Options{ParseMaster: *parseFlag})
	if err != nil {
		slog.Error("schedule sync failed", "error", err)
		return 1
	}
	slog.Info("schedule sync finished", "groups", len(result.Groups), "changes", len(result.Changes), "initial", result.Initial)
	return 0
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
	mux.HandleFunc("POST /api/v1/admin/sync", srv.Sync)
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
