// Package geoip loads a MaxMind database from PostgreSQL and resolves visitor
// countries. Parsing existing clicks runs asynchronously.
package geoip

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"strings"
	"sync/atomic"

	"github.com/Yeqingky/golinks/internal/store"
	"github.com/oschwald/maxminddb-golang/v2"
)

// Country is the resolved country for an IP.
type Country struct {
	Code string
	Name string
}

// Service holds the current MaxMind reader.
type Service struct {
	logger *slog.Logger
	reader atomic.Pointer[maxminddb.Reader]
}

// New creates an empty GeoIP service.
func New(logger *slog.Logger) *Service {
	return &Service{logger: logger}
}

// Reload loads the database stored in PostgreSQL. A missing database clears the
// current reader.
func (s *Service) Reload(ctx context.Context, st *store.Store) error {
	_, data, err := st.LoadGeoDatabase(ctx)
	if errors.Is(err, store.ErrNoGeoDatabase) {
		s.replace(nil)
		return nil
	}
	if err != nil {
		return err
	}
	return s.LoadBytes(data)
}

// LoadBytes validates and installs an in-memory MaxMind database.
func (s *Service) LoadBytes(data []byte) error {
	reader, err := maxminddb.OpenBytes(data)
	if err != nil {
		return fmt.Errorf("open geoip database: %w", err)
	}
	s.replace(reader)
	return nil
}

// Validate checks that data is a readable MaxMind database.
func Validate(data []byte) error {
	reader, err := maxminddb.OpenBytes(data)
	if err != nil {
		return err
	}
	defer reader.Close()
	if reader.Metadata.DatabaseType == "" {
		return errors.New("mmdb metadata is missing")
	}
	return nil
}

// HasDatabase reports whether a MaxMind database is loaded.
func (s *Service) HasDatabase() bool {
	return s.reader.Load() != nil
}

// Lookup resolves an IP to a country. Unknown addresses return an empty result.
func (s *Service) Lookup(ip string) Country {
	reader := s.reader.Load()
	if reader == nil {
		return Country{}
	}
	addr, err := netip.ParseAddr(strings.TrimSpace(ip))
	if err != nil {
		return Country{}
	}
	var record struct {
		Country struct {
			ISOCode string            `maxminddb:"iso_code"`
			Names   map[string]string `maxminddb:"names"`
		} `maxminddb:"country"`
	}
	result := reader.Lookup(addr)
	if !result.Found() {
		return Country{}
	}
	if err := result.Decode(&record); err != nil {
		s.logger.Warn("decode geoip record failed", "ip", ip, "error", err)
		return Country{}
	}
	code := strings.ToUpper(strings.TrimSpace(record.Country.ISOCode))
	if code == "" {
		return Country{}
	}
	name := record.Country.Names["zh-CN"]
	if name == "" {
		name = record.Country.Names["en"]
	}
	return Country{Code: code, Name: name}
}

func (s *Service) replace(reader *maxminddb.Reader) {
	previous := s.reader.Swap(reader)
	if previous != nil {
		_ = previous.Close()
	}
}
