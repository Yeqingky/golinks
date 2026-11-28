package geoip

import (
	"context"
	"log/slog"
	"time"

	"github.com/Yeqingky/golinks/internal/store"
)

const batchSize = 500

// Backfiller resolves country data for existing clicks, one row at a time.
// A copy of the ClickInfo stored on new clicks already includes country data,
// so this handles historical rows and rows created before a database was
// uploaded.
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

// Run handles trigger requests until the context is canceled.
func (b *Backfiller) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-b.trigger:
			b.backfill(ctx)
		}
	}
}

func (b *Backfiller) backfill(ctx context.Context) {
	if !b.geo.HasDatabase() {
		return
	}
	start := time.Now()
	afterID := int64(0)
	resolved := 0
	for {
		clicks, err := b.store.MissingGeoBatch(ctx, afterID, batchSize)
		if err != nil {
			b.logger.Warn("load clicks awaiting geo resolution failed", "error", err)
			return
		}
		if len(clicks) == 0 {
			break
		}
		for _, click := range clicks {
			if ctx.Err() != nil {
				return
			}
			country := b.geo.Lookup(click.IP)
			if err := b.store.UpdateClickGeo(ctx, click.ID, country.Code, country.Name); err != nil {
				b.logger.Warn("update click geolocation failed", "click_id", click.ID, "error", err)
			} else if country.Code != "" {
				resolved++
			}
			afterID = click.ID
		}
	}
	b.logger.Info("click geo backfill finished",
		"resolved", resolved,
		"duration_ms", time.Since(start).Milliseconds(),
	)
}
