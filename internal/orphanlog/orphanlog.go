// Package orphanlog buffers unmatched request records so 404 responses never
// wait on PostgreSQL. The queue is bounded; when it is full new records are
// dropped rather than blocking the request.
package orphanlog

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

const (
	queueSize       = 2048
	workerCount     = 2
	writeTimeout    = 5 * time.Second
	warnIntervalSec = 30
)

// Request is one unmatched request to persist.
type Request struct {
	DomainID   int64
	Host       string
	Path       string
	StatusCode int
	IP         string
	Referer    string
	UserAgent  string
}

// Store persists orphan requests.
type Store interface {
	RecordOrphan(
		ctx context.Context,
		domainID int64,
		host, path string,
		statusCode int,
		ip, referer, userAgent string,
	) error
}

// Recorder buffers orphan requests and drains them in the background.
type Recorder struct {
	store   Store
	logger  *slog.Logger
	jobs    chan Request
	wg      sync.WaitGroup
	mu      sync.RWMutex
	closed  bool
	dropped atomic.Int64
}

// New starts the background orphan writers.
func New(orphanStore Store, logger *slog.Logger) *Recorder {
	if logger == nil {
		logger = slog.Default()
	}
	recorder := &Recorder{
		store:  orphanStore,
		logger: logger,
		jobs:   make(chan Request, queueSize),
	}
	recorder.wg.Add(workerCount)
	for range workerCount {
		go recorder.worker()
	}
	return recorder
}

// Enqueue records an orphan request without blocking the caller. Events are
// dropped once the bounded queue is full; the newest event is rejected.
func (r *Recorder) Enqueue(req Request) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.closed {
		return
	}
	select {
	case r.jobs <- req:
	default:
		now := time.Now().Unix()
		last := r.dropped.Load()
		if now-last >= warnIntervalSec && r.dropped.CompareAndSwap(last, now) {
			r.logger.Warn("orphan request queue is full; requests are being dropped")
		}
	}
}

// Close stops new work and waits for queued requests to be written.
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
	for req := range r.jobs {
		ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
		err := r.store.RecordOrphan(
			ctx,
			req.DomainID,
			req.Host,
			req.Path,
			req.StatusCode,
			req.IP,
			req.Referer,
			req.UserAgent,
		)
		cancel()
		if err != nil {
			r.logger.Error("write orphan request failed", "host", req.Host, "error", err)
		}
	}
}
