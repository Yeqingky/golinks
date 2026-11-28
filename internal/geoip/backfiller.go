package geoip

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/Yeqingky/golinks/internal/store"
)

const (
	batchSize          = 500
	backfillMaxRetries = 4
)

// Backfiller resolves country data for existing clicks, one row at a time.
// A copy of the ClickInfo stored on new clicks already includes country data,
// so this handles historical rows and rows created before a database was loaded.
type Backfiller struct {
	store   *store.Store
	geo     *Service
	logger  *slog.Logger
	trigger chan struct{}
}

// NewBackfiller creates a backfill worker. Start Run with a long-lived context.
func NewBackfiller(st *store.Store, geo *Service, logger *slog.Logger) *Backfiller {
	return &Backfiller{
		store:   st,
		geo:     geo,
		logger:  logger,
		trigger: make(chan struct{}, 1),
	}
}

// Trigger requests a backfill pass. At most one extra pass is queued.
func (b *Backfiller) Trigger() {
	select {
	case b.trigger <- struct{}{}:
	default:
	}
}

// Run handles trigger requests until the context is canceled. A failed pass is
// retried with backoff so a transient PostgreSQL error does not leave clicks
// unresolved until the next process start or GeoIP update.
func (b *Backfiller) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-b.trigger:
			attempt := 0
			for {
				err := b.backfill(ctx)
				if err == nil {
					break
				}
				if ctx.Err() != nil {
					return
				}
				if attempt >= backfillMaxRetries {
					b.logger.Warn("geoip backfill retries exhausted", "attempts", attempt, "error", err)
					break
				}
				delay := retryDelay(attempt)
				attempt++
				b.logger.Warn("geoip backfill failed; retrying", "delay", delay.String(), "error", err)
				if !wait(ctx, delay) {
					return
				}
			}
		}
	}
}

func (b *Backfiller) backfill(ctx context.Context) error {
	if !b.geo.HasDatabase() {
		return nil
	}
	start := time.Now()
	afterID := int64(0)
	resolved := 0
	failed := 0
	for {
		clicks, err := b.store.MissingGeoBatch(ctx, afterID, batchSize)
		if err != nil {
			return fmt.Errorf("load clicks awaiting geo resolution: %w", err)
		}
		if len(clicks) == 0 {
			break
		}
		for _, click := range clicks {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			country := b.geo.Lookup(click.IP)
			if err := b.store.UpdateClickGeo(ctx, click.ID, country.Code, country.Name); err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				failed++
				b.logger.Warn("update click geolocation failed", "click_id", click.ID, "error", err)
			} else if country.Code != "" {
				resolved++
			}
			afterID = click.ID
		}
	}
	b.logger.Info("click geo backfill finished",
		"resolved", resolved,
		"failed", failed,
		"duration_ms", time.Since(start).Milliseconds(),
	)
	if failed > 0 {
		return fmt.Errorf("%d click geolocation updates failed", failed)
	}
	return nil
}
