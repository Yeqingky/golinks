package server

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/Yeqingky/golinks/internal/auth"
	"github.com/Yeqingky/golinks/internal/cache"
	"github.com/Yeqingky/golinks/internal/clicklog"
	"github.com/Yeqingky/golinks/internal/geoip"
	"github.com/Yeqingky/golinks/internal/session"
	"github.com/Yeqingky/golinks/internal/store"
	"github.com/gin-gonic/gin"
)

const (
	sessionCookieName   = "golinks_session"
	requestTimeout      = 15 * time.Second
	geoUploadTimeout    = 5 * time.Minute
	maxAPIBodyBytes     = 1 << 20
	maxGeoDBUploadBytes = 256 << 20
	usernameContextKey  = "username"
)

// Deps are the server dependencies.
type Deps struct {
	Store    *store.Store
	Cache    cache.Cache
	Clicks   *clicklog.Recorder
	Auth     *auth.Service
	Logger   *slog.Logger
	WebFS    fs.FS
	Timezone *time.Location
	Settings store.Settings
	Geo      *geoip.Service
	Backfill *geoip.Backfiller
}

// Server holds HTTP handlers and the in-memory copy of editable settings.
type Server struct {
	store      *store.Store
	cache      cache.Cache
	clicks     *clicklog.Recorder
	auth       *auth.Service
	logger     *slog.Logger
	fileServer http.Handler
	webFS      fs.FS
	timezone   *time.Location

	settingsMu sync.RWMutex
	settings   store.Settings
	geo        *geoip.Service
	backfill   *geoip.Backfiller
}

// NewRouter builds the Gin engine.
func NewRouter(deps Deps) (*gin.Engine, error) {
	logger := deps.Logger
	if logger == nil {
		logger = slog.Default()
	}
	settings := deps.Settings
	if settings.CodeMaxLength == 0 {
		settings = store.DefaultSettings()
	}
	s := &Server{
		store:      deps.Store,
		cache:      deps.Cache,
		clicks:     deps.Clicks,
		auth:       deps.Auth,
		logger:     logger,
		fileServer: http.FileServer(http.FS(deps.WebFS)),
		webFS:      deps.WebFS,
		timezone:   deps.Timezone,
		settings:   settings,
		geo:        deps.Geo,
		backfill:   deps.Backfill,
	}
	if s.timezone == nil {
		s.timezone = time.UTC
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.MaxMultipartMemory = 16 << 20
	r.Use(gin.CustomRecovery(func(c *gin.Context, recovered any) {
		s.logger.Error("panic recovered",
			"error", recovered,
			"path", c.Request.URL.Path,
			"stack", string(debug.Stack()),
		)
		jsonError(c, http.StatusInternalServerError, "服务器内部错误")
	}))
	r.Use(s.requestLogger(), s.timeout(), securityHeaders, limitAPIBody())

	// Permanent HTTP redirects are only produced by explicitly configured
	// short-link statuses and domain fallbacks.
	r.RedirectTrailingSlash = false
	r.RedirectFixedPath = false
	if err := r.SetTrustedProxies(nil); err != nil {
		return nil, fmt.Errorf("disable trusted proxies: %w", err)
	}

	r.GET("/healthz", s.health)
	r.HEAD("/healthz", s.health)
	r.GET("/robots.txt", s.robots)
	r.HEAD("/robots.txt", s.robots)

	api := r.Group("/api")
	api.GET("/setup", s.setupStatus)
	api.POST("/setup", s.setup)
	api.POST("/auth/login", s.login)
	api.POST("/auth/logout", s.logout)

	protected := api.Group("")
	protected.Use(s.requireAuth)
	protected.GET("/auth/me", s.me)
	protected.PUT("/account", s.updateAccount)
	protected.GET("/overview", s.overview)
	protected.GET("/stats", s.stats)
	protected.GET("/links", s.listLinks)
	protected.POST("/links", s.createLink)
	protected.PATCH("/links/:id", s.updateLink)
	protected.DELETE("/links/:id", s.deleteLink)
	protected.GET("/links/:id/stats", s.linkStats)
	protected.GET("/domains", s.listDomains)
	protected.POST("/domains", s.createDomain)
	protected.PATCH("/domains/:id", s.updateDomain)
	protected.DELETE("/domains/:id", s.deleteDomain)
	protected.GET("/settings", s.getSettings)
	protected.PUT("/settings", s.updateSettings)
	protected.GET("/settings/ip-sources", s.ipSources)
	protected.GET("/settings/geoip", s.geoStatus)
	protected.POST("/settings/geoip", s.uploadGeo)

	r.GET("/", s.index)
	r.HEAD("/", s.index)
	r.GET("/assets/*filepath", s.asset)
	r.HEAD("/assets/*filepath", s.asset)
	r.GET("/favicon.svg", s.asset)
	r.HEAD("/favicon.svg", s.asset)
	r.GET("/:code", s.shortLink)
	r.HEAD("/:code", s.shortLink)
	r.NoRoute(s.noRoute)

	return r, nil
}

func (s *Server) currentSettings() store.Settings {
	s.settingsMu.RLock()
	defer s.settingsMu.RUnlock()
	return s.settings
}

func (s *Server) replaceSettings(settings store.Settings) {
	s.settingsMu.Lock()
	s.settings = settings
	s.settingsMu.Unlock()
}

func (s *Server) requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		if c.Request.URL.Path == "/healthz" {
			return
		}
		s.logger.Info("http request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
			"ip", c.ClientIP(),
		)
	}
}

func (s *Server) timeout() gin.HandlerFunc {
	return func(c *gin.Context) {
		timeout := requestTimeout
		if c.Request.URL.Path == "/api/settings/geoip" {
			timeout = geoUploadTimeout
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

func securityHeaders(c *gin.Context) {
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("X-Frame-Options", "DENY")
	c.Header("Referrer-Policy", "no-referrer")
	if strings.HasPrefix(c.Request.URL.Path, "/api/") {
		c.Header("Cache-Control", "no-store")
	}
	c.Next()
}

func limitAPIBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") && c.Request.Body != nil {
			limit := int64(maxAPIBodyBytes)
			if c.Request.URL.Path == "/api/settings/geoip" {
				limit = maxGeoDBUploadBytes
			}
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		}
		c.Next()
	}
}

func (s *Server) health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (s *Server) serveIndex(c *gin.Context) {
	data, err := fs.ReadFile(s.webFS, "index.html")
	if err != nil {
		c.String(http.StatusServiceUnavailable, "前端资源未构建")
		return
	}
	c.Header("Cache-Control", "no-cache")
	c.Data(http.StatusOK, "text/html; charset=utf-8", data)
}

func (s *Server) noRoute(c *gin.Context) {
	if isAPIPath(c.Request.URL.Path) {
		jsonError(c, http.StatusNotFound, "接口不存在")
		return
	}
	host := requestHost(c)
	domain, found, err := s.lookupDomain(c.Request.Context(), host)
	if err != nil {
		s.serviceUnavailablePage(c)
		return
	}
	if found {
		s.domainNotFound(c, domain)
		return
	}
	if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead {
		s.serveIndex(c)
		return
	}
	jsonError(c, http.StatusNotFound, "资源不存在")
}

func isAPIPath(path string) bool {
	return path == "/api" || strings.HasPrefix(path, "/api/")
}

func (s *Server) setSessionCookie(c *gin.Context, token string) {
	secure := c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https")
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(session.TTL().Seconds()),
		Expires:  time.Now().Add(session.TTL()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) clearSessionCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
		HttpOnly: true,
		Secure:   c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https"),
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) requireAuth(c *gin.Context) {
	token, err := c.Cookie(sessionCookieName)
	if err != nil {
		jsonError(c, http.StatusUnauthorized, "请先登录")
		return
	}
	username, err := s.auth.Verify(c.Request.Context(), token)
	if errors.Is(err, auth.ErrInvalidSession) {
		s.clearSessionCookie(c)
		jsonError(c, http.StatusUnauthorized, "登录状态已失效")
		return
	}
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.Set(usernameContextKey, username)
	c.Next()
}
