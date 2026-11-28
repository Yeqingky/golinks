package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	// ErrNotFound is returned when a link id or code does not exist.
	ErrNotFound = errors.New("link not found")
	// ErrCodeTaken is returned when a short code is already in use.
	ErrCodeTaken = errors.New("short code already in use")
)

const (
	linkSelectColumns = `
		l.id, l.domain_id, d.host, l.code, l.url, l.title, l.tags,
		l.starts_at, l.expires_at, l.max_clicks, l.redirect_status,
		l.forward_query, l.allow_indexing, l.click_count,
		l.created_at, l.updated_at`
	linkFrom = ` FROM links l JOIN domains d ON d.id = l.domain_id`
)

// Link is a stored short link.
type Link struct {
	ID             int64      `json:"id"`
	DomainID       int64      `json:"domain_id"`
	DomainHost     string     `json:"domain_host"`
	Code           string     `json:"code"`
	URL            string     `json:"url"`
	Title          string     `json:"title"`
	Tags           []string   `json:"tags"`
	StartsAt       *time.Time `json:"starts_at"`
	ExpiresAt      *time.Time `json:"expires_at"`
	MaxClicks      *int64     `json:"max_clicks"`
	RedirectStatus *int       `json:"redirect_status"`
	ForwardQuery   bool       `json:"forward_query"`
	AllowIndexing  bool       `json:"allow_indexing"`
	ClickCount     int64      `json:"click_count"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// CreateLinkParams describes a new link.
type CreateLinkParams struct {
	DomainID       int64
	Code           string
	URL            string
	Title          string
	Tags           []string
	StartsAt       *time.Time
	ExpiresAt      *time.Time
	MaxClicks      *int64
	RedirectStatus *int
	ForwardQuery   bool
	AllowIndexing  bool
}

// UpdateLinkParams describes the complete editable state of a link.
type UpdateLinkParams struct {
	URL            string
	Title          string
	Tags           []string
	StartsAt       *time.Time
	ExpiresAt      *time.Time
	MaxClicks      *int64
	RedirectStatus *int
	ForwardQuery   bool
	AllowIndexing  bool
}

// ClickInfo is stored for every redirect.
type ClickInfo struct {
	Referer     string
	UserAgent   string
	IP          string
	CountryCode string
	CountryName string
}

// CacheEntry is the minimal redirect data warmed into Redis for one link.
type CacheEntry struct {
	ID            int64
	Code          string
	DomainHost    string
	URL           string
	Status        int
	ForwardQuery  bool
	AllowIndexing bool
	ExpiresAt     *time.Time
}

// Overview holds the dashboard counters.
type Overview struct {
	TotalLinks  int64 `json:"total_links"`
	TotalClicks int64 `json:"total_clicks"`
	Clicks7d    int64 `json:"clicks_7d"`
}

// DailyCount is one day of redirect activity.
type DailyCount struct {
	Date   string `json:"date"`
	Clicks int64  `json:"clicks"`
}

// RefererCount aggregates clicks by referer.
type RefererCount struct {
	Referer string `json:"referer"`
	Clicks  int64  `json:"clicks"`
}

// LinkStats is the analytics payload for one link.
type LinkStats struct {
	Daily    []DailyCount   `json:"daily"`
	Referers []RefererCount `json:"referers"`
}

// Store wraps all PostgreSQL access.
type Store struct {
	pool *pgxpool.Pool
}

// New creates a Store backed by pool.
func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// Ping verifies database connectivity.
func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

// CreateLink inserts a link. It returns ErrCodeTaken when code is not unique
// and ErrDomainNotFound when domain_id does not exist.
func (s *Store) CreateLink(ctx context.Context, params CreateLinkParams) (Link, error) {
	row := s.pool.QueryRow(ctx, `
		WITH inserted AS (
			INSERT INTO links (
				domain_id, code, url, title, tags, starts_at, expires_at,
				max_clicks, redirect_status, forward_query, allow_indexing
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			RETURNING *
		)
		SELECT `+linkSelectColumns+` FROM inserted l JOIN domains d ON d.id = l.domain_id`,
		params.DomainID, params.Code, params.URL, params.Title, params.Tags,
		params.StartsAt, params.ExpiresAt, params.MaxClicks, params.RedirectStatus,
		params.ForwardQuery, params.AllowIndexing,
	)
	link, err := scanLink(row)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" && pgErr.ConstraintName == "links_code_key" {
				return Link{}, ErrCodeTaken
			}
			if pgErr.Code == "23503" && pgErr.ConstraintName == "links_domain_id_fkey" {
				return Link{}, ErrDomainNotFound
			}
		}
		return Link{}, fmt.Errorf("insert link: %w", err)
	}
	return link, nil
}

// GetLinkByCode returns the link with the given code.
func (s *Store) GetLinkByCode(ctx context.Context, code string) (Link, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT `+linkSelectColumns+linkFrom+`
		WHERE l.code = $1`, code)
	return s.linkFromRow(row, "get link by code")
}

// GetLinkByID returns the link with the given id.
func (s *Store) GetLinkByID(ctx context.Context, id int64) (Link, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT `+linkSelectColumns+linkFrom+`
		WHERE l.id = $1`, id)
	return s.linkFromRow(row, "get link by id")
}

// ListLinks returns a page of links matching title, target URL or path. A
// domainID of 0 disables the domain filter.
func (s *Store) ListLinks(ctx context.Context, query string, domainID int64, limit, offset int) ([]Link, int64, error) {
	const filter = `
		WHERE ($1 = ''
			OR l.code ILIKE '%' || $1 || '%'
			OR l.title ILIKE '%' || $1 || '%'
			OR l.url ILIKE '%' || $1 || '%')
		AND ($2 = 0 OR l.domain_id = $2)`

	var total int64
	if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM links l"+filter, query, domainID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count links: %w", err)
	}

	rows, err := s.pool.Query(ctx, `
		SELECT `+linkSelectColumns+linkFrom+filter+`
		ORDER BY l.created_at DESC, l.id DESC
		LIMIT $3 OFFSET $4`, query, domainID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list links: %w", err)
	}
	defer rows.Close()

	links := make([]Link, 0, limit)
	for rows.Next() {
		link, err := scanLink(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan link: %w", err)
		}
		links = append(links, link)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list links: %w", err)
	}
	return links, total, nil
}

// UpdateLink replaces the editable fields of a link. The domain and code are
// immutable.
func (s *Store) UpdateLink(ctx context.Context, id int64, params UpdateLinkParams) (Link, error) {
	row := s.pool.QueryRow(ctx, `
		WITH updated AS (
			UPDATE links
			SET url = $2, title = $3, tags = $4, starts_at = $5,
				expires_at = $6, max_clicks = $7, redirect_status = $8,
				forward_query = $9, allow_indexing = $10, updated_at = now()
			WHERE id = $1
			RETURNING *
		)
		SELECT `+linkSelectColumns+` FROM updated l JOIN domains d ON d.id = l.domain_id`,
		id, params.URL, params.Title, params.Tags, params.StartsAt,
		params.ExpiresAt, params.MaxClicks, params.RedirectStatus,
		params.ForwardQuery, params.AllowIndexing,
	)
	link, err := scanLink(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Link{}, ErrNotFound
	}
	if err != nil {
		return Link{}, fmt.Errorf("update link: %w", err)
	}
	return link, nil
}

// DeleteLink removes a link and returns its code. Clicks are removed by the
// foreign key cascade.
func (s *Store) DeleteLink(ctx context.Context, id int64) (string, error) {
	var code string
	err := s.pool.QueryRow(ctx, "DELETE FROM links WHERE id = $1 RETURNING code", id).Scan(&code)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("delete link: %w", err)
	}
	return code, nil
}

// RecordClick inserts a click and increments the link counter atomically. It
// returns false when the link is outside its time window or has reached its
// click limit, in which case no click is recorded.
func (s *Store) RecordClick(ctx context.Context, code string, info ClickInfo) (bool, error) {
	var allowed bool
	err := s.pool.QueryRow(ctx, `
		WITH updated AS (
			UPDATE links
			SET click_count = click_count + 1
			WHERE code = $1
				AND (starts_at IS NULL OR starts_at <= now())
				AND (expires_at IS NULL OR expires_at > now())
				AND (max_clicks IS NULL OR click_count < max_clicks)
			RETURNING id
		), inserted AS (
			INSERT INTO clicks (link_id, referer, user_agent, ip, country_code, country_name)
			SELECT id, $2, $3, $4, $5, $6 FROM updated
		)
		SELECT EXISTS(SELECT 1 FROM updated)`,
		code, info.Referer, info.UserAgent, info.IP, info.CountryCode, info.CountryName,
	).Scan(&allowed)
	if err != nil {
		return false, fmt.Errorf("record click: %w", err)
	}
	return allowed, nil
}

// ListCacheEntries returns a batch of currently redirectable links for Redis
// warming. Rows are ordered by id for keyset pagination.
func (s *Store) ListCacheEntries(ctx context.Context, afterID int64, limit int) ([]CacheEntry, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT l.id, l.code, d.host, l.url,
			COALESCE(l.redirect_status, (SELECT default_redirect_status FROM app_settings WHERE id = 1)),
			l.forward_query, l.allow_indexing, l.expires_at
		FROM links l
		JOIN domains d ON d.id = l.domain_id
		WHERE l.id > $1
			AND l.max_clicks IS NULL
			AND (l.starts_at IS NULL OR l.starts_at <= now())
			AND (l.expires_at IS NULL OR l.expires_at > now())
		ORDER BY l.id
		LIMIT $2`, afterID, limit)
	if err != nil {
		return nil, fmt.Errorf("list cache entries: %w", err)
	}
	defer rows.Close()

	entries := make([]CacheEntry, 0, limit)
	for rows.Next() {
		var entry CacheEntry
		if err := rows.Scan(
			&entry.ID, &entry.Code, &entry.DomainHost, &entry.URL, &entry.Status,
			&entry.ForwardQuery, &entry.AllowIndexing, &entry.ExpiresAt,
		); err != nil {
			return nil, fmt.Errorf("scan cache entry: %w", err)
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list cache entries: %w", err)
	}
	return entries, nil
}

// Overview returns the counters shown on the dashboard.
func (s *Store) Overview(ctx context.Context) (Overview, error) {
	var overview Overview
	err := s.pool.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM links),
			(SELECT COALESCE(sum(click_count), 0) FROM links),
			(SELECT count(*) FROM clicks WHERE clicked_at >= now() - interval '7 days')
	`).Scan(&overview.TotalLinks, &overview.TotalClicks, &overview.Clicks7d)
	if err != nil {
		return Overview{}, fmt.Errorf("overview: %w", err)
	}
	return overview, nil
}

// LinkStats returns a zero-filled daily series and the top referers for the
// last days days, grouped by calendar days in loc.
func (s *Store) LinkStats(ctx context.Context, linkID int64, days int, loc *time.Location) (LinkStats, error) {
	if loc == nil {
		loc = time.UTC
	}
	now := time.Now().In(loc)
	since := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc).
		AddDate(0, 0, -(days - 1))
	sinceUTC := since.UTC()

	daily := make([]DailyCount, 0, days)
	rows, err := s.pool.Query(ctx, `
		SELECT to_char((clicked_at AT TIME ZONE $3)::date, 'YYYY-MM-DD') AS day, count(*)
		FROM clicks
		WHERE link_id = $1 AND clicked_at >= $2
		GROUP BY 1
		ORDER BY 1`, linkID, sinceUTC, loc.String())
	if err != nil {
		return LinkStats{}, fmt.Errorf("daily clicks: %w", err)
	}
	defer rows.Close()

	counts := make(map[string]int64, days)
	for rows.Next() {
		var day string
		var count int64
		if err := rows.Scan(&day, &count); err != nil {
			return LinkStats{}, fmt.Errorf("scan daily clicks: %w", err)
		}
		counts[day] = count
	}
	if err := rows.Err(); err != nil {
		return LinkStats{}, fmt.Errorf("daily clicks: %w", err)
	}
	for i := range days {
		day := since.AddDate(0, 0, i).Format("2006-01-02")
		daily = append(daily, DailyCount{Date: day, Clicks: counts[day]})
	}

	refererRows, err := s.pool.Query(ctx, `
		SELECT referer, count(*) AS clicks
		FROM clicks
		WHERE link_id = $1 AND clicked_at >= $2
		GROUP BY referer
		ORDER BY clicks DESC, referer ASC
		LIMIT 8`, linkID, sinceUTC)
	if err != nil {
		return LinkStats{}, fmt.Errorf("top referers: %w", err)
	}
	defer refererRows.Close()

	referers := make([]RefererCount, 0, 8)
	for refererRows.Next() {
		var referer string
		var clicks int64
		if err := refererRows.Scan(&referer, &clicks); err != nil {
			return LinkStats{}, fmt.Errorf("scan referer: %w", err)
		}
		referers = append(referers, RefererCount{Referer: referer, Clicks: clicks})
	}
	if err := refererRows.Err(); err != nil {
		return LinkStats{}, fmt.Errorf("top referers: %w", err)
	}

	return LinkStats{Daily: daily, Referers: referers}, nil
}

func (s *Store) linkFromRow(row pgx.Row, operation string) (Link, error) {
	link, err := scanLink(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Link{}, ErrNotFound
	}
	if err != nil {
		return Link{}, fmt.Errorf("%s: %w", operation, err)
	}
	return link, nil
}

func scanLink(row pgx.Row) (Link, error) {
	var link Link
	err := row.Scan(
		&link.ID, &link.DomainID, &link.DomainHost, &link.Code, &link.URL,
		&link.Title, &link.Tags, &link.StartsAt, &link.ExpiresAt,
		&link.MaxClicks, &link.RedirectStatus, &link.ForwardQuery,
		&link.AllowIndexing, &link.ClickCount, &link.CreatedAt, &link.UpdatedAt,
	)
	if link.Tags == nil {
		link.Tags = []string{}
	}
	return link, err
}

// NormalizeQuery trims a search term.
func NormalizeQuery(raw string) string {
	return strings.TrimSpace(raw)
}
