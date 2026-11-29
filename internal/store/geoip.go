package store

import (
	"context"
	"fmt"
)

// GeoClick is a click awaiting country resolution.
type GeoClick struct {
	ID int64
	IP string
}

// MissingGeoBatch returns unresolved clicks ordered by id for keyset paging.
func (s *Store) MissingGeoBatch(ctx context.Context, afterID int64, limit int) ([]GeoClick, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, ip FROM clicks
		WHERE country_code = '' AND ip <> '' AND referer <> '' AND id > $1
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
