// Package clicklog writes click analytics asynchronously so redirect responses
// are never delayed by PostgreSQL.
package clicklog

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Yeqingky/golinks/internal/geoip"
	"github.com/Yeqingky/golinks/internal/store"
)

const (
	queueSize       = 8192
	workerCount     = 2
	writeTimeout    = 5 * time.Second
	warnIntervalSec = 30
)

type job struct {
	code string
	info store.ClickInfo
}

// ClickStore persists a click and reports whether the link was still allowed.
type ClickStore interface {
	RecordClick(ctx context.Context, code string, info store.ClickInfo) (bool, error)
}

// LinkCache is the subset of the cache needed after a rejected click.
type LinkCache interface {
	Delete(ctx context.Context, code string) error
}

// GeoResolver resolves an IP to a country.
type GeoResolver interface {
	Lookup(ip string) geoip.Country
}

// Recorder buffers click events and drains them in the background.
type Recorder struct {
	store   ClickStore
	cache   LinkCache
	geo     GeoResolver
	logger  *slog.Logger
	jobs    chan job
	wg      sync.WaitGroup
	mu      sync.RWMutex
	closed  bool
	dropped atomic.Int64
}

// New starts the background click writers.
func New(clickStore ClickStore, linkCache LinkCache, geo GeoResolver, logger *slog.Logger) *Recorder {
	recorder := &Recorder{
		store:  clickStore,
		cache:  linkCache,
		geo:    geo,
		logger: logger,
		jobs:   make(chan job, queueSize),
	}
	recorder.wg.Add(workerCount)
	for range workerCount {
		go recorder.worker()
	}
	return recorder
}

// Enqueue records a click without blocking the redirect response.
func (r *Recorder) Enqueue(code string, info store.ClickInfo) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.closed {
		return
	}
	select {
	case r.jobs <- job{code: code, info: info}:
	default:
		now := time.Now().Unix()
		last := r.dropped.Load()
		if now-last >= warnIntervalSec && r.dropped.CompareAndSwap(last, now) {
			r.logger.Warn("click log queue is full; events are being dropped")
		}
	}
}

// Close stops new work and waits for queued clicks to be written.
func (r *Recorder) Close() {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return
	}
	r.closed = true
	close(r.jobs)
	r.mu.Unlock()
	r.wg.Wait()
}

func (r *Recorder) worker() {
	defer r.wg.Done()
	for item := range r.jobs {
		if r.geo != nil {
			country := r.geo.Lookup(item.info.IP)
			item.info.CountryCode = country.Code
			item.info.CountryName = country.Name
		}
		ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
		allowed, err := r.store.RecordClick(ctx, item.code, item.info)
		if err != nil {
			r.logger.Error("write click log failed", "code", item.code, "error", err)
			cancel()
			continue
		}
		if !allowed {
			if err := r.cache.Delete(ctx, item.code); err != nil {
				r.logger.Warn("evict inactive link cache failed", "code", item.code, "error", err)
			}
		}
		cancel()
	}
}
