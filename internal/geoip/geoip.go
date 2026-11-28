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
	s.install(reader)
	return nil
}

// install swaps in an already validated reader and closes the previous one.
func (s *Service) install(reader *maxminddb.Reader) {
	s.mu.Lock()
	previous := s.reader
	s.reader = reader
	if previous != nil {
		_ = previous.Close()
	}
	s.mu.Unlock()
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
	if err := probeDatabase(reader); err != nil {
		_ = reader.Close()
		return nil, fmt.Errorf("validate geoip database: %w", err)
	}
	return reader, nil
}

// HasDatabase reports whether a MaxMind database is loaded.
func (s *Service) HasDatabase() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.reader != nil
}

const validationIP = "8.8.8.8"

type ipinfoRecord struct {
	CountryCode string `maxminddb:"country_code"`
	Country     string `maxminddb:"country"`
}

func countryFromRecord(record ipinfoRecord) Country {
	code := strings.ToUpper(strings.TrimSpace(record.CountryCode))
	if code == "" {
		return Country{}
	}
	return Country{Code: code, Name: strings.TrimSpace(record.Country)}
}

func probeDatabase(reader *maxminddb.Reader) error {
	addr, err := netip.ParseAddr(validationIP)
	if err != nil {
		return err
	}
	result := reader.Lookup(addr)
	if !result.Found() {
		return fmt.Errorf("validation IP %s not found in mmdb", validationIP)
	}
	var record ipinfoRecord
	if err := result.Decode(&record); err != nil {
		return fmt.Errorf("decode validation IP %s: %w", validationIP, err)
	}
	if countryFromRecord(record).Code == "" {
		return fmt.Errorf("validation IP %s has an empty country_code", validationIP)
	}
	return nil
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
	var record ipinfoRecord
	result := reader.Lookup(addr)
	if !result.Found() {
		return Country{}
	}
	if err := result.Decode(&record); err != nil {
		s.logger.Warn("decode geoip record failed", "ip", ip, "error", err)
		return Country{}
	}
	return countryFromRecord(record)
}
