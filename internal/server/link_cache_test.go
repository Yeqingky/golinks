package server

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/Yeqingky/golinks/internal/cache"
	"github.com/Yeqingky/golinks/internal/store"
)

type cacheSpy struct {
	events    []string
	setErr    error
	deleteErr error
	ttl       time.Duration
	snapshot  cache.Snapshot
}

func (c *cacheSpy) Enabled() bool { return true }

func (c *cacheSpy) Get(context.Context, string) (cache.Snapshot, bool) {
	return cache.Snapshot{}, false
}

func (c *cacheSpy) Set(_ context.Context, _ string, snapshot cache.Snapshot, ttl time.Duration) error {
	c.events = append(c.events, "set")
	c.snapshot = snapshot
	c.ttl = ttl
	return c.setErr
}

func (c *cacheSpy) Delete(context.Context, string) error {
	c.events = append(c.events, "delete")
	return c.deleteErr
}

func (c *cacheSpy) GetDomain(context.Context, string) (cache.Domain, bool) {
	return cache.Domain{}, false
}

func (c *cacheSpy) SetDomain(context.Context, cache.Domain) error { return nil }
func (c *cacheSpy) DeleteDomain(context.Context, string) error    { return nil }
func (c *cacheSpy) DeleteAll(context.Context) error               { return nil }
func (c *cacheSpy) Check(context.Context) error                   { return nil }
func (c *cacheSpy) ConfigureMemory(context.Context, int) error    { return nil }
func (c *cacheSpy) Close() error                                  { return nil }

func TestSyncLinkCacheEvictsBeforeSet(t *testing.T) {
	spy := &cacheSpy{}
	s := &Server{
		cache:    spy,
		logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		settings: store.DefaultSettings(),
	}
	expires := time.Now().Add(time.Hour)
	link := store.Link{
		Code:       "abc",
		DomainHost: "go.example",
		URL:        "https://example.com/new",
		ExpiresAt:  &expires,
	}

	s.syncLinkCache(context.Background(), link)

	if len(spy.events) != 2 || spy.events[0] != "delete" || spy.events[1] != "set" {
		t.Fatalf("cache events = %v, want delete then set", spy.events)
	}
	if spy.ttl != cache.MaxLinkTTL {
		t.Fatalf("cache ttl = %v, want %v", spy.ttl, cache.MaxLinkTTL)
	}
	if spy.snapshot.URL != link.URL || spy.snapshot.ExpiresAt == nil || !spy.snapshot.ExpiresAt.Equal(expires) {
		t.Fatalf("cache snapshot = %+v, want target and expiry", spy.snapshot)
	}
}

func TestSyncLinkCacheDeletesInactiveLink(t *testing.T) {
	spy := &cacheSpy{}
	s := &Server{
		cache:    spy,
		logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		settings: store.DefaultSettings(),
	}
	maxClicks := int64(1)
	s.syncLinkCache(context.Background(), store.Link{
		Code:       "abc",
		DomainHost: "go.example",
		URL:        "https://example.com",
		MaxClicks:  &maxClicks,
	})

	if len(spy.events) != 1 || spy.events[0] != "delete" {
		t.Fatalf("cache events = %v, want one delete", spy.events)
	}
}

func TestSyncLinkCacheEvictsAfterSetFailure(t *testing.T) {
	spy := &cacheSpy{setErr: errors.New("redis unavailable")}
	s := &Server{
		cache:    spy,
		logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		settings: store.DefaultSettings(),
	}
	s.syncLinkCache(context.Background(), store.Link{
		Code:       "abc",
		DomainHost: "go.example",
		URL:        "https://example.com",
	})

	if len(spy.events) != 3 || spy.events[0] != "delete" || spy.events[1] != "set" || spy.events[2] != "delete" {
		t.Fatalf("cache events = %v, want delete, set, delete", spy.events)
	}
}
