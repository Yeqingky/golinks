// Package clicklog buffers ref logs and click counters in memory and flushes
// them to PostgreSQL every 20 seconds, so redirect responses never wait on
// database writes and no Redis involvement is required.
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
	flushInterval   = 20 * time.Second
	flushTimeout    = 5 * time.Second
	maxPendingRefs  = 8192
	warnIntervalSec = 30
)

// ClickStore persists buffered counters and referer entries.
type ClickStore interface {
	ReserveClick(ctx context.Context, code string) (bool, error)
	FlushRefs(ctx context.Context, counts map[string]int64, refs []store.RefLog) error
}

// GeoResolver resolves an IP to a country.
type GeoResolver interface {
	Lookup(ip string) geoip.Country
}

// Recorder buffers click events in process memory and drains them periodically.
type Recorder struct {
	store  ClickStore
	geo    GeoResolver
	logger *slog.Logger

	mu      sync.Mutex
	refs    []store.RefLog
	counts  map[string]int64
	closed  bool
	dropped atomic.Int64

	done     chan struct{}
	finished chan struct{}
}

// New starts the background flush loop.
func New(clickStore ClickStore, geo GeoResolver, logger *slog.Logger) *Recorder {
	recorder := &Recorder{
		store:    clickStore,
		geo:      geo,
		logger:   logger,
		counts:   make(map[string]int64),
		done:     make(chan struct{}),
		finished: make(chan struct{}),
	}
	go recorder.run()
	return recorder
}

// Enqueue records a click that has not updated the database counter yet.
func (r *Recorder) Enqueue(code string, info store.ClickInfo) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return
	}
	r.counts[code]++
	r.appendRef(code, info)
}

// EnqueueReserved records a click whose counter was already updated by
// ReserveClick, for click-limited links.
func (r *Recorder) EnqueueReserved(code string, info store.ClickInfo) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return
	}
	r.appendRef(code, info)
}

func (r *Recorder) appendRef(code string, info store.ClickInfo) {
	if info.Referer == "" {
		return
	}
	if len(r.refs) >= maxPendingRefs {
		now := time.Now().Unix()
		last := r.dropped.Load()
		if now-last >= warnIntervalSec && r.dropped.CompareAndSwap(last, now) {
			r.logger.Warn("ref buffer is full; new ref entries are being dropped")
		}
		return
	}
	r.refs = append(r.refs, store.RefLog{
		Code:        code,
		ClickedAt:   info.ClickedAt,
		Referer:     info.Referer,
		UserAgent:   info.UserAgent,
		IP:          info.IP,
		CountryCode: info.CountryCode,
		CountryName: info.CountryName,
	})
}

// Close stops new work, flushes the remaining buffer, and waits for the flush
// loop to exit.
func (r *Recorder) Close() {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return
	}
	r.closed = true
	close(r.done)
	r.mu.Unlock()
	<-r.finished
}

func (r *Recorder) run() {
	defer close(r.finished)
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			r.flush()
		case <-r.done:
			r.flush()
			return
		}
	}
}

func (r *Recorder) flush() {
	r.mu.Lock()
	if len(r.refs) == 0 && len(r.counts) == 0 {
		r.mu.Unlock()
		return
	}
	refs := r.refs
	counts := r.counts
	r.refs = nil
	r.counts = make(map[string]int64)
	r.mu.Unlock()

	if r.geo != nil {
		for i := range refs {
			country := r.geo.Lookup(refs[i].IP)
			refs[i].CountryCode = country.Code
			refs[i].CountryName = country.Name
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), flushTimeout)
	err := r.store.FlushRefs(ctx, counts, refs)
	cancel()
	if err != nil {
		r.mu.Lock()
		r.refs = append(refs, r.refs...)
		for code, delta := range counts {
			r.counts[code] += delta
		}
		r.mu.Unlock()
		r.logger.Error("flush ref logs failed; kept in memory", "refs", len(refs), "links", len(counts), "error", err)
	}
}
