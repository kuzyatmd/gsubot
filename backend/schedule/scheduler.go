package schedule

import (
	"context"
	"log/slog"
	"os"
	"time"
)

// ParseUpdateInterval reads SCHEDULE_UPDATE_INTERVAL, defaulting to one hour.
func ParseUpdateInterval() time.Duration {
	raw := os.Getenv("SCHEDULE_UPDATE_INTERVAL")
	if raw == "" {
		return time.Hour
	}
	if d, err := time.ParseDuration(raw); err == nil && d > 0 {
		return d
	}
	return time.Hour
}

// StartScheduler periodically reparses schedules until ctx is cancelled.
func StartScheduler(ctx context.Context, updater *Updater, interval time.Duration, log *slog.Logger) {
	if log == nil {
		log = slog.Default()
	}
	if interval <= 0 {
		interval = time.Hour
	}
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				log.Info("scheduled schedule update started")
				if err := updater.Run(); err != nil {
					log.Error("scheduled schedule update failed", "error", err)
				}
			}
		}
	}()
}
