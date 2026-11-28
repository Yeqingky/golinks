// Package warm asynchronously fills Redis with the redirect rules that are
// currently active. All CRUD and analytics remain in PostgreSQL.
package warm

import (
	"context"
	"log/slog"
	"time"

	"github.com/Yeqingky/golinks/internal/cache"
	"github.com/Yeqingky/golinks/internal/store"
)

const (
	batchSize    = 500
	checkTimeout = 5 * time.Second
	retryDelay   = 30 * time.Second
)

// Warmer copies domains and short-link redirect data from PostgreSQL into Redis.
type Warmer struct {
	Store  *store.Store
	Cache  cache.Cache
	Logger *slog.Logger
}

// Run waits for Redis, applies cache performance settings and warms redirect
// rules. It exits after one successful warm or when ctx is cancelled.
func (w *Warmer) Run(ctx context.Context) {
	if !w.Cache.Enabled() {
		return
	}

	for {
		checkCtx, cancel := context.WithTimeout(ctx, checkTimeout)
		err := w.Cache.Check(checkCtx)
		cancel()
		if err == nil {
			break
		}
		w.Logger.Warn("redis cache is not ready; will retry", "error", err)
		if !sleep(ctx, retryDelay) {
			return
		}
	}

	for {
		err := w.warm(ctx)
		if err == nil {
			return
		}
		if ctx.Err() != nil {
			return
		}
		w.Logger.Warn("redis cache warm failed; will retry", "error", err)
		if !sleep(ctx, retryDelay) {
			return
		}
	}
}

func (w *Warmer) warm(ctx context.Context) error {
	settings, err := w.Store.GetSettings(ctx)
	if err != nil {
		return err
	}
	if err := w.Cache.ConfigureMemory(ctx, settings.RedisMaxMemoryMB); err != nil {
		w.Logger.Warn("apply redis memory settings failed", "error", err)
	}

	domains, err := w.Store.ListDomains(ctx)
	if err != nil {
		return err
	}
	// Remove entries left by earlier processes. Legacy link entries were written
	// without a TTL, so a stale target could otherwise survive indefinitely.
	if err := w.Cache.DeleteAll(ctx); err != nil {
		return err
	}
	for _, domain := range domains {
		rule := cache.Domain{
			ID:          domain.ID,
			Host:        domain.Host,
			BaseURL:     domain.BaseURL,
			NotFoundURL: domain.NotFoundURL,
			InvalidURL:  domain.InvalidURL,
		}
		if err := w.Cache.SetDomain(ctx, rule); err != nil {
			return err
		}
	}

	afterID := int64(0)
	warmed := 0
	for {
		entries, err := w.Store.ListCacheEntries(ctx, afterID, batchSize)
		if err != nil {
			return err
		}
		if len(entries) == 0 {
			break
		}
		for _, entry := range entries {
			ttl := cache.LinkTTL(entry.ExpiresAt, time.Now())
			if ttl <= 0 {
				continue
			}
			snapshot := cache.Snapshot{
				Host:          entry.DomainHost,
				URL:           entry.URL,
				Status:        entry.Status,
				ForwardQuery:  entry.ForwardQuery,
				AllowIndexing: entry.AllowIndexing,
				ExpiresAt:     entry.ExpiresAt,
			}
			if err := w.Cache.Set(ctx, entry.Code, snapshot, ttl); err != nil {
				return err
			}
			warmed++
		}
		afterID = entries[len(entries)-1].ID
	}

	w.Logger.Info("redis redirect cache warmed", "domains", len(domains), "links", warmed)
	return nil
}

func sleep(ctx context.Context, duration time.Duration) bool {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
