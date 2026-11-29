package cache

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	connectTimeout  = 100 * time.Millisecond
	readTimeout     = 50 * time.Millisecond
	writeTimeout    = 50 * time.Millisecond
	queryTimeout    = 100 * time.Millisecond
	warnInterval    = 30 * time.Second
	linkKeyPrefix   = "golinks:link:"
	domainKeyPrefix = "golinks:domain:"
	allKeysPattern  = "golinks:*"

	// MaxLinkTTL bounds every redirect entry. A failed invalidation or write
	// must not keep serving an old target until Redis is restarted.
	MaxLinkTTL = 5 * time.Minute

	// DomainTTL bounds stale domain rules if an explicit invalidation fails.
	DomainTTL = 5 * time.Minute
)

// ErrDisabled is returned by no-op cache checks.
var ErrDisabled = errors.New("cache disabled")

// Snapshot is the redirect data cached for a short code. The key holds the
// path; the value carries host, target URL, redirect status, per-link flags and
// expiry.
type Snapshot struct {
	Host          string     `json:"host"`
	URL           string     `json:"url"`
	Status        int        `json:"status"`
	ForwardQuery  bool       `json:"forward_query"`
	AllowIndexing bool       `json:"allow_indexing"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
}

// LinkTTL returns a Redis lifetime no longer than MaxLinkTTL. A value of zero
// means the link is already expired and must not be cached.
func LinkTTL(expiresAt *time.Time, now time.Time) time.Duration {
	if expiresAt == nil {
		return MaxLinkTTL
	}
	ttl := expiresAt.Sub(now)
	if ttl <= 0 {
		return 0
	}
	if ttl > MaxLinkTTL {
		return MaxLinkTTL
	}
	return ttl
}

// Domain is the cached redirect rule set for one host.
type Domain struct {
	ID          int64  `json:"id"`
	Host        string `json:"host"`
	BaseURL     string `json:"base_url"`
	NotFoundURL string `json:"not_found_url"`
	InvalidURL  string `json:"invalid_url"`
}

// Cache abstracts the optional Redis redirect cache. Reads degrade to misses
// when Redis is unavailable.
type Cache interface {
	Enabled() bool
	Get(ctx context.Context, code string) (Snapshot, bool)
	Set(ctx context.Context, code string, snapshot Snapshot, ttl time.Duration) error
	Delete(ctx context.Context, code string) error
	GetDomain(ctx context.Context, host string) (Domain, bool)
	SetDomain(ctx context.Context, domain Domain) error
	DeleteDomain(ctx context.Context, host string) error
	DeleteAll(ctx context.Context) error
	Check(ctx context.Context) error
	ConfigureMemory(ctx context.Context, maxMemoryMB int) error
	Close() error
}

// Options are the Redis startup settings.
type Options struct {
	Enabled  bool
	Addr     string
	Password string
	DB       int
}

// New returns a Redis-backed cache or a no-op cache. Redis availability is
// checked in the background so HTTP serving can start immediately.
func New(opts Options, logger *slog.Logger) Cache {
	if !opts.Enabled {
		return noopCache{}
	}
	client := redis.NewClient(redisOptions(opts))
	return &redisCache{client: client, logger: logger}
}

func redisOptions(opts Options) *redis.Options {
	return &redis.Options{
		Addr:                  opts.Addr,
		Password:              opts.Password,
		DB:                    opts.DB,
		DialTimeout:           connectTimeout,
		DialerRetries:         1,
		ReadTimeout:           readTimeout,
		WriteTimeout:          writeTimeout,
		MaxRetries:            -1,
		ContextTimeoutEnabled: true,
	}
}

type redisCache struct {
	client   *redis.Client
	logger   *slog.Logger
	breaker  breaker
	lastWarn atomic.Int64
}

func (c *redisCache) Enabled() bool {
	return true
}

func queryContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, queryTimeout)
}

func (c *redisCache) readContext(ctx context.Context) (context.Context, context.CancelFunc, bool) {
	if !c.breaker.allow(time.Now()) {
		return nil, nil, false
	}
	ctx, cancel := queryContext(ctx)
	return ctx, cancel, true
}

func (c *redisCache) Get(ctx context.Context, code string) (Snapshot, bool) {
	ctx, cancel, ok := c.readContext(ctx)
	if !ok {
		return Snapshot{}, false
	}
	defer cancel()

	raw, err := c.client.Get(ctx, key(code)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			c.breaker.success()
		} else {
			c.breaker.failure(time.Now())
			c.warn("redis get failed", code, err)
		}
		return Snapshot{}, false
	}
	c.breaker.success()

	var snapshot Snapshot
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		c.warn("redis cached value is invalid", code, err)
		_ = c.client.Del(ctx, key(code)).Err()
		return Snapshot{}, false
	}
	return snapshot, true
}

func (c *redisCache) Set(ctx context.Context, code string, snapshot Snapshot, ttl time.Duration) error {
	if ttl <= 0 {
		return errors.New("link cache ttl must be positive")
	}
	if ttl > MaxLinkTTL {
		ttl = MaxLinkTTL
	}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	ctx, cancel := queryContext(ctx)
	defer cancel()
	if err := c.client.Set(ctx, key(code), raw, ttl).Err(); err != nil {
		c.warn("redis set failed", code, err)
		return err
	}
	return nil
}

func (c *redisCache) Delete(ctx context.Context, code string) error {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	if err := c.client.Del(ctx, key(code)).Err(); err != nil {
		c.warn("redis delete failed", code, err)
		return err
	}
	return nil
}

func (c *redisCache) GetDomain(ctx context.Context, host string) (Domain, bool) {
	ctx, cancel, ok := c.readContext(ctx)
	if !ok {
		return Domain{}, false
	}
	defer cancel()

	raw, err := c.client.Get(ctx, domainKey(host)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			c.breaker.success()
		} else {
			c.breaker.failure(time.Now())
			c.warn("redis domain get failed", host, err)
		}
		return Domain{}, false
	}
	c.breaker.success()

	var domain Domain
	if err := json.Unmarshal(raw, &domain); err != nil {
		c.warn("redis cached domain is invalid", host, err)
		_ = c.client.Del(ctx, domainKey(host)).Err()
		return Domain{}, false
	}
	return domain, true
}

func (c *redisCache) SetDomain(ctx context.Context, domain Domain) error {
	raw, err := json.Marshal(domain)
	if err != nil {
		return err
	}
	ctx, cancel := queryContext(ctx)
	defer cancel()
	if err := c.client.Set(ctx, domainKey(domain.Host), raw, DomainTTL).Err(); err != nil {
		c.warn("redis domain set failed", domain.Host, err)
		return err
	}
	return nil
}

func (c *redisCache) DeleteDomain(ctx context.Context, host string) error {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	if err := c.client.Del(ctx, domainKey(host)).Err(); err != nil {
		c.warn("redis domain delete failed", host, err)
		return err
	}
	return nil
}

func (c *redisCache) DeleteAll(ctx context.Context) error {
	var cursor uint64
	for {
		scanCtx, cancel := queryContext(ctx)
		keys, next, err := c.client.Scan(scanCtx, cursor, allKeysPattern, 500).Result()
		cancel()
		if err != nil {
			c.warn("redis scan failed", "", err)
			return err
		}
		if len(keys) > 0 {
			deleteCtx, cancel := queryContext(ctx)
			err := c.client.Del(deleteCtx, keys...).Err()
			cancel()
			if err != nil {
				c.warn("redis bulk delete failed", "", err)
				return err
			}
		}
		cursor = next
		if cursor == 0 {
			return nil
		}
	}
}

func (c *redisCache) Check(ctx context.Context) error {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	if err := c.client.Ping(ctx).Err(); err != nil {
		c.warn("redis ping failed", "", err)
		return err
	}
	return nil
}

func (c *redisCache) ConfigureMemory(ctx context.Context, maxMemoryMB int) error {
	if maxMemoryMB < 0 {
		return errors.New("max memory must not be negative")
	}
	bytes := int64(maxMemoryMB) * 1024 * 1024
	queryCtx, cancel := queryContext(ctx)
	err := c.client.ConfigSet(queryCtx, "maxmemory", strconv.FormatInt(bytes, 10)).Err()
	cancel()
	if err != nil {
		return err
	}
	queryCtx, cancel = queryContext(ctx)
	defer cancel()
	if err := c.client.ConfigSet(queryCtx, "maxmemory-policy", "allkeys-lfu").Err(); err != nil {
		return err
	}
	return nil
}

func (c *redisCache) Close() error {
	return c.client.Close()
}

func (c *redisCache) warn(message, code string, err error) {
	now := time.Now().Unix()
	last := c.lastWarn.Load()
	if now-last < int64(warnInterval.Seconds()) {
		return
	}
	if c.lastWarn.CompareAndSwap(last, now) {
		c.logger.Warn(message, "code", code, "error", err)
	}
}

type noopCache struct{}

func (noopCache) Enabled() bool                                              { return false }
func (noopCache) Get(context.Context, string) (Snapshot, bool)               { return Snapshot{}, false }
func (noopCache) Set(context.Context, string, Snapshot, time.Duration) error { return nil }
func (noopCache) Delete(context.Context, string) error                       { return nil }
func (noopCache) SetDomain(context.Context, Domain) error                    { return nil }
func (noopCache) GetDomain(context.Context, string) (Domain, bool)           { return Domain{}, false }
func (noopCache) DeleteDomain(context.Context, string) error                 { return nil }
func (noopCache) DeleteAll(context.Context) error                            { return nil }
func (noopCache) Check(context.Context) error                                { return ErrDisabled }
func (noopCache) ConfigureMemory(context.Context, int) error                 { return nil }
func (noopCache) Close() error                                               { return nil }

func key(code string) string {
	return linkKeyPrefix + code
}

func domainKey(host string) string {
	return domainKeyPrefix + host
}
