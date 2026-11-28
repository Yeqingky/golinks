package server

import (
	"context"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Yeqingky/golinks/internal/cache"
	"github.com/Yeqingky/golinks/internal/clientip"
	"github.com/Yeqingky/golinks/internal/orphanlog"
	"github.com/Yeqingky/golinks/internal/store"
	"github.com/gin-gonic/gin"
)

const (
	notFoundPage = `<!doctype html>
<html lang="zh-CN">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>短链不可用</title>
<style>body{margin:0;min-height:100vh;display:grid;place-items:center;background:#eeeff8;color:#232323;font-family:system-ui,sans-serif}main{text-align:center;padding:2rem}a{color:#2078cf}</style>
</head>
<body><main><h1>短链不存在或已过期</h1><p><a href="/">返回首页</a></p></main></body>
</html>`

	unavailablePage = `<!doctype html>
<html lang="zh-CN">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>服务暂时不可用</title>
<style>body{margin:0;min-height:100vh;display:grid;place-items:center;background:#eeeff8;color:#232323;font-family:system-ui,sans-serif}main{text-align:center;padding:2rem}</style>
</head>
<body><main><h1>服务暂时不可用</h1><p>请稍后再试。</p></main></body>
</html>`
)

// requestHost returns the normalized host from the Host header without a port.
func requestHost(c *gin.Context) string {
	host := strings.TrimSpace(c.Request.Host)
	if split, _, err := net.SplitHostPort(host); err == nil {
		host = split
	}
	return strings.ToLower(strings.TrimSuffix(host, "."))
}

// lookupDomain reads redirect rules from Redis first, then PostgreSQL, caching
// the result for subsequent requests.
func (s *Server) lookupDomain(ctx context.Context, host string) (cache.Domain, bool, error) {
	if domain, ok := s.cache.GetDomain(ctx, host); ok {
		return domain, true, nil
	}
	domain, err := s.store.GetDomainByHost(ctx, host)
	if errors.Is(err, store.ErrDomainNotFound) {
		return cache.Domain{}, false, nil
	}
	if err != nil {
		return cache.Domain{}, false, err
	}
	rule := cache.Domain{
		ID:          domain.ID,
		Host:        domain.Host,
		BaseURL:     domain.BaseURL,
		NotFoundURL: domain.NotFoundURL,
		InvalidURL:  domain.InvalidURL,
	}
	if err := s.cache.SetDomain(ctx, rule); err != nil {
		s.logger.Warn("cache domain rule failed", "host", host, "error", err)
	}
	return rule, true, nil
}

func (s *Server) index(c *gin.Context) {
	host := requestHost(c)
	domain, found, err := s.lookupDomain(c.Request.Context(), host)
	if err != nil {
		s.serviceUnavailablePage(c)
		return
	}
	if !found {
		c.Header("Cache-Control", "no-store")
		c.Redirect(http.StatusFound, "/admin")
		return
	}
	if domain.BaseURL == "" {
		s.renderNotFound(c, &domain, notFoundPage, http.StatusNotFound)
		return
	}
	s.fallbackRedirect(c, domain.BaseURL)
}

func (s *Server) admin(c *gin.Context) {
	s.serveIndex(c)
}

func (s *Server) asset(c *gin.Context) {
	path := strings.TrimPrefix(c.Request.URL.Path, "/")
	if _, err := fs.Stat(s.webFS, path); err != nil {
		host := requestHost(c)
		domain, found, domainErr := s.lookupDomain(c.Request.Context(), host)
		if domainErr != nil {
			s.serviceUnavailablePage(c)
			return
		}
		if found {
			s.domainNotFound(c, domain)
			return
		}
		c.Status(http.StatusNotFound)
		return
	}
	if strings.HasPrefix(c.Request.URL.Path, "/assets/") {
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
	}
	s.fileServer.ServeHTTP(c.Writer, c.Request)
}

func (s *Server) shortLink(c *gin.Context) {
	code := c.Param("code")
	host := requestHost(c)
	if strings.Contains(code, ".") {
		s.handleDomainNotFound(c, host)
		return
	}

	snapshot, ok := s.cache.Get(c.Request.Context(), code)
	if ok && snapshot.Host == host {
		if snapshot.ExpiresAt == nil || snapshot.ExpiresAt.After(time.Now()) {
			s.enqueueClick(c, code)
			s.redirectLink(c, snapshot)
			return
		}
		if err := s.cache.Delete(c.Request.Context(), code); err != nil {
			s.logger.Warn("evict expired link cache failed", "code", code, "error", err)
		}
	}

	link, err := s.store.GetLinkByCode(c.Request.Context(), code)
	if errors.Is(err, store.ErrNotFound) {
		s.handleInvalidShortLink(c, host)
		return
	}
	if err != nil {
		s.logger.Error("resolve short code failed", "code", code, "error", err)
		s.serviceUnavailablePage(c)
		return
	}
	if link.DomainHost != host || !linkActive(link) {
		s.handleInvalidShortLink(c, host)
		return
	}

	settings := s.currentSettings()
	snapshot = snapshotFromLink(link, settings)
	if link.MaxClicks != nil {
		info := s.clickInfo(c)
		if s.geo != nil {
			country := s.geo.Lookup(info.IP)
			info.CountryCode = country.Code
			info.CountryName = country.Name
		}
		allowed, err := s.store.RecordClick(c.Request.Context(), code, info)
		if err != nil {
			s.logger.Error("record limited click failed", "code", code, "error", err)
			s.serviceUnavailablePage(c)
			return
		}
		if !allowed {
			s.handleInvalidShortLink(c, host)
			return
		}
		s.redirectLink(c, snapshot)
		return
	}

	ttl := cache.LinkTTL(link.ExpiresAt, time.Now())
	if ttl > 0 {
		if err := s.cache.Set(c.Request.Context(), code, snapshot, ttl); err != nil {
			s.logger.Warn("cache short link failed", "code", code, "error", err)
			if derr := s.cache.Delete(c.Request.Context(), code); derr != nil {
				s.logger.Warn("evict short link after cache write failure failed", "code", code, "error", derr)
			}
		}
	}
	s.enqueueClick(c, code)
	s.redirectLink(c, snapshot)
}

func (s *Server) handleInvalidShortLink(c *gin.Context, host string) {
	domain, found, err := s.lookupDomain(c.Request.Context(), host)
	if err != nil {
		s.serviceUnavailablePage(c)
		return
	}
	if !found {
		s.notFound(c)
		return
	}
	if domain.InvalidURL != "" {
		s.fallbackRedirect(c, domain.InvalidURL)
		return
	}
	s.renderNotFound(c, &domain, notFoundPage, http.StatusNotFound)
}

func (s *Server) handleDomainNotFound(c *gin.Context, host string) {
	domain, found, err := s.lookupDomain(c.Request.Context(), host)
	if err != nil {
		s.serviceUnavailablePage(c)
		return
	}
	if !found {
		s.notFound(c)
		return
	}
	s.domainNotFound(c, domain)
}

func (s *Server) domainNotFound(c *gin.Context, domain cache.Domain) {
	if domain.NotFoundURL != "" {
		s.fallbackRedirect(c, domain.NotFoundURL)
		return
	}
	s.renderNotFound(c, &domain, notFoundPage, http.StatusNotFound)
}

func (s *Server) notFound(c *gin.Context) {
	if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead {
		c.String(http.StatusNotFound, "资源不存在")
		return
	}
	jsonError(c, http.StatusNotFound, "资源不存在")
}

func (s *Server) redirectLink(c *gin.Context, snapshot cache.Snapshot) {
	s.redirect(c, snapshot.Status, buildRedirectURL(snapshot.URL, c.Request.URL.RawQuery, snapshot.ForwardQuery), snapshot.AllowIndexing)
}

func (s *Server) fallbackRedirect(c *gin.Context, target string) {
	status := s.currentSettings().DefaultRedirectStatus
	s.redirect(c, status, target, false)
}

func (s *Server) redirect(c *gin.Context, status int, target string, allowIndexing bool) {
	if !validRedirectStatus(status) {
		status = http.StatusFound
	}
	c.Header("Cache-Control", "no-store")
	if !allowIndexing {
		c.Header("X-Robots-Tag", "noindex, nofollow")
	}
	c.Redirect(status, target)
}

func (s *Server) enqueueClick(c *gin.Context, code string) {
	if s.clicks == nil {
		return
	}
	s.clicks.Enqueue(code, s.clickInfo(c))
}

func (s *Server) clickInfo(c *gin.Context) store.ClickInfo {
	settings := s.currentSettings()
	return store.ClickInfo{
		Referer:   cut(c.GetHeader("Referer"), 1024),
		UserAgent: cut(c.GetHeader("User-Agent"), 512),
		IP:        cut(clientip.Resolve(c.Request, settings.IPSource), 64),
	}
}

func (s *Server) renderNotFound(c *gin.Context, domain *cache.Domain, page string, status int) {
	s.recordOrphan(c, domain, status)
	c.Header("Cache-Control", "no-store")
	c.Header("X-Robots-Tag", "noindex, nofollow")
	c.Data(status, "text/html; charset=utf-8", []byte(page))
}

func (s *Server) recordOrphan(c *gin.Context, domain *cache.Domain, status int) {
	settings := s.currentSettings()
	if !settings.RecordOrphans || domain == nil || s.orphans == nil {
		return
	}
	ip := clientip.Resolve(c.Request, settings.IPSource)
	s.orphans.Enqueue(orphanlog.Request{
		DomainID:   domain.ID,
		Host:       domain.Host,
		Path:       cut(c.Request.URL.RequestURI(), 2048),
		StatusCode: status,
		IP:         cut(ip, 64),
		Referer:    cut(c.GetHeader("Referer"), 1024),
		UserAgent:  cut(c.GetHeader("User-Agent"), 512),
	})
}

func (s *Server) serviceUnavailablePage(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("X-Robots-Tag", "noindex, nofollow")
	c.Data(http.StatusServiceUnavailable, "text/html; charset=utf-8", []byte(unavailablePage))
}

func (s *Server) robots(c *gin.Context) {
	host := requestHost(c)
	domain, found, err := s.lookupDomain(c.Request.Context(), host)
	if err != nil {
		c.String(http.StatusServiceUnavailable, "服务暂时不可用")
		return
	}

	var builder strings.Builder
	builder.WriteString("User-agent: *\n")
	builder.WriteString("Disallow: /\n")
	if found {
		codes, err := s.store.IndexableCodes(c.Request.Context(), domain.ID)
		if err != nil {
			s.logger.Error("load indexable codes failed", "domain", domain.Host, "error", err)
			c.String(http.StatusServiceUnavailable, "服务暂时不可用")
			return
		}
		for _, code := range codes {
			builder.WriteString("Allow: /")
			builder.WriteString(code)
			builder.WriteString("\n")
		}
	}
	c.Header("Cache-Control", "no-cache")
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(builder.String()))
}

func validRedirectStatus(status int) bool {
	switch status {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		return true
	default:
		return false
	}
}

func snapshotFromLink(link store.Link, settings store.Settings) cache.Snapshot {
	status := settings.DefaultRedirectStatus
	if link.RedirectStatus != nil {
		status = *link.RedirectStatus
	}
	return cache.Snapshot{
		Host:          link.DomainHost,
		URL:           link.URL,
		Status:        status,
		ForwardQuery:  link.ForwardQuery,
		AllowIndexing: link.AllowIndexing,
		ExpiresAt:     link.ExpiresAt,
	}
}

func linkActive(link store.Link) bool {
	now := time.Now()
	if link.StartsAt != nil && link.StartsAt.After(now) {
		return false
	}
	if link.ExpiresAt != nil && !link.ExpiresAt.After(now) {
		return false
	}
	return link.MaxClicks == nil || link.ClickCount < *link.MaxClicks
}

func buildRedirectURL(target, rawQuery string, forward bool) string {
	if !forward || rawQuery == "" {
		return target
	}
	parsed, err := url.Parse(target)
	if err != nil {
		return target
	}
	incoming, err := url.ParseQuery(rawQuery)
	if err != nil {
		return target
	}
	query := parsed.Query()
	for key, values := range incoming {
		for _, value := range values {
			query.Add(key, value)
		}
	}
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func cut(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return value[:limit]
}
