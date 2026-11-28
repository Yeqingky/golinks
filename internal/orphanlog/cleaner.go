package orphanlog

import (
	"context"
	"log/slog"
	"time"

	"github.com/Yeqingky/golinks/internal/store"
)

const (
	cleanupInterval = time.Hour
	cleanupTimeout  = time.Minute
)

// CleanerStore exposes the settings and deletion operation used by retention.
type CleanerStore interface {
	GetSettings(ctx context.Context) (store.Settings, error)
	DeleteOrphansBefore(ctx context.Context, before time.Time) (int64, error)
}

// RunCleaner deletes expired orphan requests immediately and then every hour.
// It reads the retention period from current settings before each run.
func RunCleaner(ctx context.Context, store CleanerStore, logger *slog.Logger) {
	if logger == nil {
		logger = slog.Default()
	}
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		cleanupOnce(ctx, store, logger)
		timer.Reset(cleanupInterval)
	}
}

func cleanupOnce(ctx context.Context, store CleanerStore, logger *slog.Logger) {
	cleanupCtx, cancel := context.WithTimeout(ctx, cleanupTimeout)
	defer cancel()

	settings, err := store.GetSettings(cleanupCtx)
	if err != nil {
		if ctx.Err() == nil {
			logger.Warn("load orphan retention settings failed", "error", err)
		}
		return
	}
	if settings.OrphanRetentionDays <= 0 {
		return
	}
	cutoff := time.Now().AddDate(0, 0, -settings.OrphanRetentionDays)
	deleted, err := store.DeleteOrphansBefore(cleanupCtx, cutoff)
	if err != nil {
		if ctx.Err() == nil {
			logger.Warn("delete expired orphan requests failed", "error", err)
		}
		return
	}
	if deleted > 0 {
		logger.Info("expired orphan requests deleted",
			"count", deleted,
			"retention_days", settings.OrphanRetentionDays,
		)
	}
}
