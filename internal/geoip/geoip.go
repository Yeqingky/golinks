// Package geoip loads a MaxMind database from the filesystem and resolves
// visitor countries. Historical clicks can be backfilled asynchronously.
package geoip

import (
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"strings"
	"sync"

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
	mu     sync.RWMutex
	reader *maxminddb.Reader
}

// New creates an empty GeoIP service.
func New(logger *slog.Logger) *Service {
	return &Service{logger: logger}
}

// LoadFile opens a MaxMind database and installs it atomically. On failure the
// currently loaded database remains active.
func (s *Service) LoadFile(path string) error {
	reader, err := openDatabase(path)
	if err != nil {
		return err
	}

	s.mu.Lock()
	previous := s.reader
	s.reader = reader
	if previous != nil {
		_ = previous.Close()
	}
	s.mu.Unlock()
	return nil
}

func openDatabase(path string) (*maxminddb.Reader, error) {
	reader, err := maxminddb.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open geoip database: %w", err)
	}
	if reader.Metadata.DatabaseType == "" {
		_ = reader.Close()
		return nil, errors.New("mmdb metadata is missing")
	}
	return reader, nil
}

func validateDatabaseFile(path string) error {
	reader, err := openDatabase(path)
	if err != nil {
		return err
	}
	return reader.Close()
}

// HasDatabase reports whether a MaxMind database is loaded.
func (s *Service) HasDatabase() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.reader != nil
}

// Lookup resolves an IP to a country. Unknown addresses return an empty result.
func (s *Service) Lookup(ip string) Country {
	s.mu.RLock()
	defer s.mu.RUnlock()
	reader := s.reader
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
