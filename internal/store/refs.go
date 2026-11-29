package store

import (
	"context"
	"fmt"
	"time"
)

// RefLog is a buffered referer entry waiting to be flushed to PostgreSQL.
type RefLog struct {
	Code        string
	ClickedAt   time.Time
	Referer     string
	UserAgent   string
	IP          string
	CountryCode string
	CountryName string
}

// RefRecord is one referer log entry. Country fields are filled asynchronously.
type RefRecord struct {
	ID          int64     `json:"id"`
	LinkID      int64     `json:"link_id"`
	DomainHost  string    `json:"domain_host"`
	Code        string    `json:"code"`
	Referer     string    `json:"referer"`
	IP          string    `json:"ip"`
	CountryCode string    `json:"country_code"`
	CountryName string    `json:"country_name"`
	FlagCode    string    `json:"flag_code"`
	ClickedAt   time.Time `json:"clicked_at"`
}

// FlushRefs writes buffered click counters and referer entries in one
// transaction. The caller owns the buffers and must retry the same data when an
// error is returned.
func (s *Store) FlushRefs(ctx context.Context, counts map[string]int64, refs []RefLog) error {
	if len(counts) == 0 && len(refs) == 0 {
		return nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin ref flush: %w", err)
	}
	defer func() {
		_ = tx.Rollback(context.Background())
	}()

	if len(counts) > 0 {
		codes := make([]string, 0, len(counts))
		deltas := make([]int64, 0, len(counts))
		for code, delta := range counts {
			codes = append(codes, code)
			deltas = append(deltas, delta)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE links AS l
			SET click_count = l.click_count + v.delta
			FROM (
				SELECT unnest($1::text[]) AS code, unnest($2::bigint[]) AS delta
			) AS v
			WHERE l.code = v.code`, codes, deltas); err != nil {
			return fmt.Errorf("flush click counters: %w", err)
		}
	}

	if len(refs) > 0 {
		codes := make([]string, 0, len(refs))
		times := make([]time.Time, 0, len(refs))
		referers := make([]string, 0, len(refs))
		agents := make([]string, 0, len(refs))
		ips := make([]string, 0, len(refs))
		countryCodes := make([]string, 0, len(refs))
		countryNames := make([]string, 0, len(refs))
		for _, ref := range refs {
			codes = append(codes, ref.Code)
			times = append(times, ref.ClickedAt)
			referers = append(referers, ref.Referer)
			agents = append(agents, ref.UserAgent)
			ips = append(ips, ref.IP)
			countryCodes = append(countryCodes, ref.CountryCode)
			countryNames = append(countryNames, ref.CountryName)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO clicks (link_id, clicked_at, referer, user_agent, ip, country_code, country_name)
			SELECT l.id, v.clicked_at, v.referer, v.user_agent, v.ip, v.country_code, v.country_name
			FROM unnest(
				$1::text[], $2::timestamptz[], $3::text[], $4::text[],
				$5::text[], $6::text[], $7::text[]
			) AS v(code, clicked_at, referer, user_agent, ip, country_code, country_name)
			JOIN links l ON l.code = v.code
			WHERE v.referer <> ''`,
			codes, times, referers, agents, ips, countryCodes, countryNames); err != nil {
			return fmt.Errorf("flush ref logs: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit ref flush: %w", err)
	}
	return nil
}

// ListRefs returns referer log entries and their total count. Query matches
// visible ref fields and domainID of 0 disables the domain filter.
func (s *Store) ListRefs(ctx context.Context, query string, domainID int64, limit, offset int) ([]RefRecord, int64, error) {
	const filter = `
		WHERE c.referer <> ''
			AND ($1 = ''
				OR c.referer ILIKE '%' || $1 || '%'
				OR c.ip ILIKE '%' || $1 || '%'
				OR c.country_name ILIKE '%' || $1 || '%'
				OR c.country_code ILIKE '%' || $1 || '%'
				OR l.code ILIKE '%' || $1 || '%'
				OR l.title ILIKE '%' || $1 || '%'
				OR d.host ILIKE '%' || $1 || '%')
			AND ($2 = 0 OR l.domain_id = $2)`

	var total int64
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*)
		FROM clicks c
		JOIN links l ON l.id = c.link_id
		JOIN domains d ON d.id = l.domain_id`+filter,
		query, domainID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count refs: %w", err)
	}

	rows, err := s.pool.Query(ctx, `
		SELECT c.id, c.link_id, l.code, d.host, c.referer, c.ip,
			c.country_code, c.country_name, c.clicked_at
		FROM clicks c
		JOIN links l ON l.id = c.link_id
		JOIN domains d ON d.id = l.domain_id`+filter+`
		ORDER BY c.clicked_at DESC, c.id DESC
		LIMIT $3 OFFSET $4`, query, domainID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list refs: %w", err)
	}
	defer rows.Close()

	refs := make([]RefRecord, 0, limit)
	for rows.Next() {
		var ref RefRecord
		if err := rows.Scan(
			&ref.ID, &ref.LinkID, &ref.Code, &ref.DomainHost, &ref.Referer, &ref.IP,
			&ref.CountryCode, &ref.CountryName, &ref.ClickedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan ref: %w", err)
		}
		refs = append(refs, ref)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list refs: %w", err)
	}
	return refs, total, nil
}
