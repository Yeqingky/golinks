package clicklog

import (
	"context"
	"log/slog"
	"sync"
	"testing"

	"github.com/Yeqingky/golinks/internal/geoip"
	"github.com/Yeqingky/golinks/internal/store"
)

type fakeStore struct {
	mu      sync.Mutex
	counts  map[string]int64
	refs    []store.RefLog
	allowed bool
	err     error
}

func (f *fakeStore) ReserveClick(context.Context, string) (bool, error) {
	return f.allowed, nil
}

func (f *fakeStore) FlushRefs(_ context.Context, counts map[string]int64, refs []store.RefLog) error {
	if f.err != nil {
		return f.err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.counts = make(map[string]int64, len(counts))
	for code, delta := range counts {
		f.counts[code] = delta
	}
	f.refs = append([]store.RefLog(nil), refs...)
	return nil
}

type fakeGeo struct{}

func (fakeGeo) Lookup(ip string) geoip.Country {
	if ip == "203.0.113.10" {
		return geoip.Country{Code: "CN", Name: "China"}
	}
	return geoip.Country{}
}

func TestRecorderFlushesReferedClick(t *testing.T) {
	clickStore := &fakeStore{allowed: true}
	recorder := New(clickStore, fakeGeo{}, slog.Default())
	recorder.Enqueue("abc", store.ClickInfo{Referer: "https://example.com", IP: "203.0.113.10"})
	recorder.flush()

	if len(clickStore.refs) != 1 {
		t.Fatalf("refs = %d, want 1", len(clickStore.refs))
	}
	ref := clickStore.refs[0]
	if ref.Code != "abc" || ref.Referer != "https://example.com" {
		t.Fatalf("ref = %+v", ref)
	}
	if ref.CountryCode != "CN" || ref.CountryName != "China" {
		t.Fatalf("ref country = %q %q, want CN China", ref.CountryCode, ref.CountryName)
	}
	if clickStore.counts["abc"] != 1 {
		t.Fatalf("count = %d, want 1", clickStore.counts["abc"])
	}
	recorder.Close()
}

func TestRecorderSkipsRefForDirectVisit(t *testing.T) {
	clickStore := &fakeStore{allowed: true}
	recorder := New(clickStore, fakeGeo{}, slog.Default())
	recorder.Enqueue("abc", store.ClickInfo{IP: "203.0.113.10"})
	recorder.flush()

	if len(clickStore.refs) != 0 {
		t.Fatalf("refs = %d, want 0", len(clickStore.refs))
	}
	if clickStore.counts["abc"] != 1 {
		t.Fatalf("count = %d, want 1", clickStore.counts["abc"])
	}
	recorder.Close()
}

func TestRecorderReservedClickDoesNotCountTwice(t *testing.T) {
	clickStore := &fakeStore{allowed: true}
	recorder := New(clickStore, fakeGeo{}, slog.Default())
	recorder.EnqueueReserved("abc", store.ClickInfo{Referer: "https://example.com", IP: "203.0.113.10"})
	recorder.flush()

	if len(clickStore.refs) != 1 {
		t.Fatalf("refs = %d, want 1", len(clickStore.refs))
	}
	if len(clickStore.counts) != 0 {
		t.Fatalf("counts = %v, want empty", clickStore.counts)
	}
	recorder.Close()
}

func TestRecorderFlushesOnClose(t *testing.T) {
	clickStore := &fakeStore{allowed: true}
	recorder := New(clickStore, nil, slog.Default())
	recorder.Enqueue("abc", store.ClickInfo{Referer: "https://example.com"})
	recorder.Close()

	if len(clickStore.refs) != 1 || clickStore.counts["abc"] != 1 {
		t.Fatalf("close flush = %d refs, count %d", len(clickStore.refs), clickStore.counts["abc"])
	}
	recorder.Enqueue("abc", store.ClickInfo{Referer: "https://example.com"})
}
