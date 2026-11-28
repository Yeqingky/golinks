package store

import (
	"context"
	"fmt"
	"time"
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

// DeleteOrphansBefore removes requests older than the cutoff in bounded
// batches so a large backlog does not hold a long lock.
func (s *Store) DeleteOrphansBefore(ctx context.Context, before time.Time) (int64, error) {
	const batchSize = 1000
	var total int64
	for {
		tag, err := s.pool.Exec(ctx, `
			DELETE FROM orphan_requests
			WHERE id IN (
				SELECT id FROM orphan_requests
				WHERE created_at < $1
				ORDER BY created_at
				LIMIT $2
			)`, before, batchSize)
		if err != nil {
			return total, fmt.Errorf("delete orphan requests: %w", err)
		}
		deleted := tag.RowsAffected()
		total += deleted
		if deleted < batchSize {
			return total, nil
		}
	}
}
