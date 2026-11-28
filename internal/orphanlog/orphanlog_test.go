package orphanlog

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"
)

type captureStore struct {
	requests chan Request
}

func (s *captureStore) RecordOrphan(
	_ context.Context,
	domainID int64,
	host, path string,
	statusCode int,
	ip, referer, userAgent string,
) error {
	s.requests <- Request{
		DomainID:   domainID,
		Host:       host,
		Path:       path,
		StatusCode: statusCode,
		IP:         ip,
		Referer:    referer,
		UserAgent:  userAgent,
	}
	return nil
}

func TestRecorderWritesRequest(t *testing.T) {
	store := &captureStore{requests: make(chan Request, 1)}
	recorder := New(store, slog.New(slog.NewTextHandler(io.Discard, nil)))
	defer recorder.Close()

	want := Request{
		DomainID:   7,
		Host:       "go.example",
		Path:       "/missing",
		StatusCode: 404,
		IP:         "203.0.113.10",
		Referer:    "https://example.com",
		UserAgent:  "test",
	}
	recorder.Enqueue(want)

	select {
	case got := <-store.requests:
		if got != want {
			t.Fatalf("recorded request = %+v, want %+v", got, want)
		}
	case <-time.After(time.Second):
		t.Fatal("orphan request was not written")
	}
}
