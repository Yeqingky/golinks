package clicklog

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/Yeqingky/golinks/internal/geoip"
	"github.com/Yeqingky/golinks/internal/store"
)

type fakeStore struct {
	channel chan store.ClickInfo
	allowed bool
	err     error
}

func (f *fakeStore) RecordClick(ctx context.Context, code string, info store.ClickInfo) (bool, error) {
	if code != "abc" {
		return false, errors.New("unexpected code")
	}
	f.channel <- info
	return f.allowed, f.err
}

type fakeGeo struct{}

func (fakeGeo) Lookup(ip string) geoip.Country {
	if ip == "203.0.113.10" {
		return geoip.Country{Code: "CN", Name: "China"}
	}
	return geoip.Country{}
}

func TestRecorderWritesQueuedClick(t *testing.T) {
	events := make(chan store.ClickInfo, 1)
	recorder := New(&fakeStore{channel: events, allowed: true}, noopDelete{}, fakeGeo{}, slog.Default())
	recorder.Enqueue("abc", store.ClickInfo{IP: "203.0.113.10"})

	select {
	case info := <-events:
		if info.IP != "203.0.113.10" {
			t.Fatalf("click IP = %q", info.IP)
		}
		if info.CountryCode != "CN" || info.CountryName != "China" {
			t.Fatalf("click country = %q %q, want CN China", info.CountryCode, info.CountryName)
		}
	case <-time.After(time.Second):
		t.Fatal("click was not written")
	}
	recorder.Close()
}

type noopDelete struct{}

func (noopDelete) Delete(context.Context, string) error { return nil }

func TestRecorderStopsAfterClose(t *testing.T) {
	recorder := New(&fakeStore{channel: make(chan store.ClickInfo, 10), allowed: true}, noopDelete{}, nil, slog.Default())
	recorder.Close()
	recorder.Enqueue("abc", store.ClickInfo{})
}
