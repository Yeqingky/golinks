package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	// ErrDomainNotFound means the domain does not exist.
	ErrDomainNotFound = errors.New("domain not found")
	// ErrDomainExists means the host is already registered.
	ErrDomainExists = errors.New("domain already exists")
	// ErrDomainHasLinks means the domain still has links and cannot be deleted.
	ErrDomainHasLinks = errors.New("domain still has links")
)

const domainSelectColumns = `
	d.id, d.host, COALESCE(d.base_url, ''), COALESCE(d.not_found_url, ''),
	COALESCE(d.invalid_url, ''), d.created_at, d.updated_at`

// Domain is a registered short-link host with redirect fallbacks.
type Domain struct {
	ID          int64     `json:"id"`
	Host        string    `json:"host"`
	BaseURL     string    `json:"base_url"`
	NotFoundURL string    `json:"not_found_url"`
	InvalidURL  string    `json:"invalid_url"`
	LinkCount   int64     `json:"link_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// DomainParams describes the editable state of a domain.
type DomainParams struct {
	Host        string
	BaseURL     string
	NotFoundURL string
	InvalidURL  string
}

// ListDomains returns all domains with their link counts.
func (s *Store) ListDomains(ctx context.Context) ([]Domain, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+domainSelectColumns+`, count(l.id)
		FROM domains d
		LEFT JOIN links l ON l.domain_id = d.id
		GROUP BY d.id
		ORDER BY d.host`)
	if err != nil {
		return nil, fmt.Errorf("list domains: %w", err)
	}
	defer rows.Close()

	domains := make([]Domain, 0, 8)
	for rows.Next() {
		var domain Domain
		if err := rows.Scan(
			&domain.ID, &domain.Host, &domain.BaseURL, &domain.NotFoundURL,
			&domain.InvalidURL, &domain.CreatedAt, &domain.UpdatedAt, &domain.LinkCount,
		); err != nil {
			return nil, fmt.Errorf("scan domain: %w", err)
		}
		domains = append(domains, domain)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list domains: %w", err)
	}
	return domains, nil
}

// GetDomainByID returns one domain by its id.
func (s *Store) GetDomainByID(ctx context.Context, id int64) (Domain, error) {
	var domain Domain
	err := s.pool.QueryRow(ctx, `
		SELECT `+domainSelectColumns+`, 0
		FROM domains d WHERE d.id = $1`, id,
	).Scan(
		&domain.ID, &domain.Host, &domain.BaseURL, &domain.NotFoundURL,
		&domain.InvalidURL, &domain.CreatedAt, &domain.UpdatedAt, &domain.LinkCount,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Domain{}, ErrDomainNotFound
	}
	if err != nil {
		return Domain{}, fmt.Errorf("get domain by id: %w", err)
	}
	return domain, nil
}

// GetDomainByHost returns the domain used to serve the given request host.
func (s *Store) GetDomainByHost(ctx context.Context, host string) (Domain, error) {
	var domain Domain
	err := s.pool.QueryRow(ctx, `
		SELECT `+domainSelectColumns+`, 0
		FROM domains d WHERE d.host = $1`, host,
	).Scan(
		&domain.ID, &domain.Host, &domain.BaseURL, &domain.NotFoundURL,
		&domain.InvalidURL, &domain.CreatedAt, &domain.UpdatedAt, &domain.LinkCount,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Domain{}, ErrDomainNotFound
	}
	if err != nil {
		return Domain{}, fmt.Errorf("get domain by host: %w", err)
	}
	return domain, nil
}

// CreateDomain registers a host. It returns ErrDomainExists on duplicate hosts.
func (s *Store) CreateDomain(ctx context.Context, params DomainParams) (Domain, error) {
	var domain Domain
	err := s.pool.QueryRow(ctx, `
		INSERT INTO domains (host, base_url, not_found_url, invalid_url)
		VALUES ($1, NULLIF($2, ''), NULLIF($3, ''), NULLIF($4, ''))
		RETURNING id, host, COALESCE(base_url, ''), COALESCE(not_found_url, ''),
			COALESCE(invalid_url, ''), created_at, updated_at, 0`,
		params.Host, params.BaseURL, params.NotFoundURL, params.InvalidURL,
	).Scan(
		&domain.ID, &domain.Host, &domain.BaseURL, &domain.NotFoundURL,
		&domain.InvalidURL, &domain.CreatedAt, &domain.UpdatedAt, &domain.LinkCount,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Domain{}, ErrDomainExists
		}
		return Domain{}, fmt.Errorf("create domain: %w", err)
	}
	return domain, nil
}

// UpdateDomain replaces the editable state of a domain.
func (s *Store) UpdateDomain(ctx context.Context, id int64, params DomainParams) (Domain, error) {
	var domain Domain
	err := s.pool.QueryRow(ctx, `
		UPDATE domains
		SET host = $2, base_url = NULLIF($3, ''), not_found_url = NULLIF($4, ''),
			invalid_url = NULLIF($5, ''), updated_at = now()
		WHERE id = $1
		RETURNING id, host, COALESCE(base_url, ''), COALESCE(not_found_url, ''),
			COALESCE(invalid_url, ''), created_at, updated_at, 0`,
		id, params.Host, params.BaseURL, params.NotFoundURL, params.InvalidURL,
	).Scan(
		&domain.ID, &domain.Host, &domain.BaseURL, &domain.NotFoundURL,
		&domain.InvalidURL, &domain.CreatedAt, &domain.UpdatedAt, &domain.LinkCount,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Domain{}, ErrDomainNotFound
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Domain{}, ErrDomainExists
		}
		return Domain{}, fmt.Errorf("update domain: %w", err)
	}
	return domain, nil
}

// DeleteDomain removes a domain without links and returns its host.
func (s *Store) DeleteDomain(ctx context.Context, id int64) (string, error) {
	var host string
	err := s.pool.QueryRow(ctx, "DELETE FROM domains WHERE id = $1 RETURNING host", id).Scan(&host)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrDomainNotFound
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return "", ErrDomainHasLinks
		}
		return "", fmt.Errorf("delete domain: %w", err)
	}
	return host, nil
}

// IndexableCodes returns the codes on a domain that are currently active and
// explicitly allow search engine indexing.
func (s *Store) IndexableCodes(ctx context.Context, domainID int64) ([]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT code FROM links
		WHERE domain_id = $1
			AND allow_indexing
			AND (starts_at IS NULL OR starts_at <= now())
			AND (expires_at IS NULL OR expires_at > now())
			AND (max_clicks IS NULL OR click_count < max_clicks)
		ORDER BY code`, domainID)
	if err != nil {
		return nil, fmt.Errorf("list indexable codes: %w", err)
	}
	defer rows.Close()

	codes := make([]string, 0, 16)
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, fmt.Errorf("scan indexable code: %w", err)
		}
		codes = append(codes, code)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list indexable codes: %w", err)
	}
	return codes, nil
}
