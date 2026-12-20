package compiler

import (
	"log/slog"

	"gsubot/internal/schedule"
)

// Bus receives schedule change events for future Telegram delivery.
type Bus interface {
	Publish(events []schedule.ChangeEvent)
}

// LogBus writes change events to the application logger.
type LogBus struct {
	Log *slog.Logger
}

func (b LogBus) Publish(events []schedule.ChangeEvent) {
	log := b.Log
	if log == nil {
		log = slog.Default()
	}
	if len(events) == 0 {
		log.Info("schedule diff: no changes")
		return
	}
	for _, ev := range events {
		log.Info("schedule change",
			"kind", ev.Kind,
			"faculty", ev.Key.Faculty,
			"group", ev.Key.Group,
			"day", ev.Key.Day,
			"pair", ev.Key.Pair,
			"week_type", ev.Key.WeekType,
			"subgroup", ev.Key.Subgroup,
			"fields", ev.Fields,
			"reason", ev.Reason,
		)
	}
}

// MemoryBus stores published events; used in tests.
type MemoryBus struct {
	Events []schedule.ChangeEvent
}

func (b *MemoryBus) Publish(events []schedule.ChangeEvent) {
	b.Events = append(b.Events, events...)
}
