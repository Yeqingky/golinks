package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrNoGeoDatabase = errors.New("geoip database not configured")

// GeoDatabase describes an uploaded MaxMind database.
type GeoDatabase struct {
	Filename   string    `json:"filename"`
	UploadedAt time.Time `json:"uploaded_at"`
}

// SaveGeoDatabase stores or replaces the MaxMind database.
func (s *Store) SaveGeoDatabase(ctx context.Context, filename string, data []byte) (GeoDatabase, error) {
	var geo GeoDatabase
	err := s.pool.QueryRow(ctx, `
		INSERT INTO geoip_database (id, filename, data, uploaded_at)
		VALUES (1, $1, $2, now())
		ON CONFLICT (id) DO UPDATE
		SET filename = EXCLUDED.filename, data = EXCLUDED.data, uploaded_at = now()
		RETURNING filename, uploaded_at`, filename, data,
	).Scan(&geo.Filename, &geo.UploadedAt)
	if err != nil {
		return GeoDatabase{}, fmt.Errorf("save geoip database: %w", err)
	}
	return geo, nil
}

// LoadGeoDatabase returns the stored MaxMind database bytes.
func (s *Store) LoadGeoDatabase(ctx context.Context) (GeoDatabase, []byte, error) {
	var geo GeoDatabase
	var data []byte
	err := s.pool.QueryRow(ctx, `
		SELECT filename, uploaded_at, data FROM geoip_database WHERE id = 1`,
	).Scan(&geo.Filename, &geo.UploadedAt, &data)
	if errors.Is(err, pgx.ErrNoRows) {
		return GeoDatabase{}, nil, ErrNoGeoDatabase
	}
	if err != nil {
		return GeoDatabase{}, nil, fmt.Errorf("load geoip database: %w", err)
	}
	return geo, data, nil
}

// GeoDatabaseStatus returns metadata without loading the database bytes.
func (s *Store) GeoDatabaseStatus(ctx context.Context) (GeoDatabase, error) {
	var geo GeoDatabase
	err := s.pool.QueryRow(ctx, `
		SELECT filename, uploaded_at FROM geoip_database WHERE id = 1`,
	).Scan(&geo.Filename, &geo.UploadedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return GeoDatabase{}, ErrNoGeoDatabase
	}
	if err != nil {
		return GeoDatabase{}, fmt.Errorf("get geoip status: %w", err)
	}
	return geo, nil
}

// GeoClick is a click awaiting country resolution.
type GeoClick struct {
	ID int64
	IP string
}

// MissingGeoBatch returns unresolved clicks ordered by id for keyset paging.
func (s *Store) MissingGeoBatch(ctx context.Context, afterID int64, limit int) ([]GeoClick, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, ip FROM clicks
		WHERE country_code = '' AND ip <> '' AND id > $1
		ORDER BY id
		LIMIT $2`, afterID, limit)
	if err != nil {
		return nil, fmt.Errorf("list missing geo clicks: %w", err)
	}
	defer rows.Close()

	clicks := make([]GeoClick, 0, limit)
	for rows.Next() {
		var click GeoClick
		if err := rows.Scan(&click.ID, &click.IP); err != nil {
			return nil, fmt.Errorf("scan missing geo click: %w", err)
		}
		clicks = append(clicks, click)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list missing geo clicks: %w", err)
	}
	return clicks, nil
}

// UpdateClickGeo writes a resolved country for one click.
func (s *Store) UpdateClickGeo(ctx context.Context, clickID int64, countryCode, countryName string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE clicks SET country_code = $2, country_name = $3 WHERE id = $1`,
		clickID, countryCode, countryName,
	)
	if err != nil {
		return fmt.Errorf("update click geo: %w", err)
	}
	return nil
}

// ResetClickGeo clears stored country data so a new database can be applied to
// all existing clicks.
func (s *Store) ResetClickGeo(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `UPDATE clicks SET country_code = '', country_name = ''`)
	if err != nil {
		return fmt.Errorf("reset click geo: %w", err)
	}
	return nil
}

// LinkRank is one row of the link visit ranking.
type LinkRank struct {
	ID         int64  `json:"id"`
	Code       string `json:"code"`
	Title      string `json:"title"`
	DomainHost string `json:"domain_host"`
	Clicks     int64  `json:"clicks"`
}

// CountryRank is one row of the country visit ranking.
type CountryRank struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Clicks int64  `json:"clicks"`
}

// Rankings returns link and country visit rankings since the given time. A nil
// since value means all time.
func (s *Store) Rankings(ctx context.Context, since *time.Time, limit int) ([]LinkRank, []CountryRank, error) {
	var sinceArg any
	if since != nil {
		sinceArg = since
	}

	linkRows, err := s.pool.Query(ctx, `
		SELECT l.id, l.code, l.title, d.host, count(*) AS clicks
		FROM clicks c
		JOIN links l ON l.id = c.link_id
		JOIN domains d ON d.id = l.domain_id
		WHERE ($1::timestamptz IS NULL OR c.clicked_at >= $1)
		GROUP BY l.id, l.code, l.title, d.host
		ORDER BY clicks DESC, l.code ASC
		LIMIT $2`, sinceArg, limit)
	if err != nil {
		return nil, nil, fmt.Errorf("link ranking: %w", err)
	}
	defer linkRows.Close()

	links := make([]LinkRank, 0, limit)
	for linkRows.Next() {
		var rank LinkRank
		if err := linkRows.Scan(&rank.ID, &rank.Code, &rank.Title, &rank.DomainHost, &rank.Clicks); err != nil {
			return nil, nil, fmt.Errorf("scan link rank: %w", err)
		}
		links = append(links, rank)
	}
	if err := linkRows.Err(); err != nil {
		return nil, nil, fmt.Errorf("link ranking: %w", err)
	}

	countryRows, err := s.pool.Query(ctx, `
		SELECT country_code, max(country_name) AS name, count(*) AS clicks
		FROM clicks
		WHERE country_code <> '' AND ($1::timestamptz IS NULL OR clicked_at >= $1)
		GROUP BY country_code
		ORDER BY clicks DESC, country_code ASC
		LIMIT $2`, sinceArg, limit)
	if err != nil {
		return nil, nil, fmt.Errorf("country ranking: %w", err)
	}
	defer countryRows.Close()

	countries := make([]CountryRank, 0, limit)
	for countryRows.Next() {
		var rank CountryRank
		if err := countryRows.Scan(&rank.Code, &rank.Name, &rank.Clicks); err != nil {
			return nil, nil, fmt.Errorf("scan country rank: %w", err)
		}
		countries = append(countries, rank)
	}
	if err := countryRows.Err(); err != nil {
		return nil, nil, fmt.Errorf("country ranking: %w", err)
	}

	return links, countries, nil
}
