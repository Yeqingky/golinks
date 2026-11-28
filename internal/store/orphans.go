package store

import (
	"context"
	"fmt"
)

// RecordOrphan stores an unmatched request. Failures are the caller's to log.
func (s *Store) RecordOrphan(
	ctx context.Context,
	domainID int64,
	host, path string,
	statusCode int,
	ip, referer, userAgent string,
) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO orphan_requests (domain_id, host, path, status_code, ip, referer, user_agent)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		domainID, host, path, statusCode, ip, referer, userAgent,
	)
	if err != nil {
		return fmt.Errorf("record orphan request: %w", err)
	}
	return nil
}
