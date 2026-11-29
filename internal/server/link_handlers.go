package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/Yeqingky/golinks/internal/cache"
	"github.com/Yeqingky/golinks/internal/shortcode"
	"github.com/Yeqingky/golinks/internal/store"
	"github.com/gin-gonic/gin"
)

type createLinkRequest struct {
	DomainID       int64      `json:"domain_id"`
	URL            string     `json:"url"`
	Code           string     `json:"code"`
	Title          string     `json:"title"`
	Tags           []string   `json:"tags"`
	StartsAt       *time.Time `json:"starts_at"`
	ExpiresAt      *time.Time `json:"expires_at"`
	MaxClicks      *int64     `json:"max_clicks"`
	RedirectStatus *int       `json:"redirect_status"`
	ForwardQuery   bool       `json:"forward_query"`
	AllowIndexing  bool       `json:"allow_indexing"`
}

type updateLinkRequest struct {
	DomainID       *int64       `json:"domain_id"`
	Code           *string      `json:"code"`
	URL            *string      `json:"url"`
	Title          *string      `json:"title"`
	Tags           *[]string    `json:"tags"`
	StartsAt       optionalTime `json:"starts_at"`
	ExpiresAt      optionalTime `json:"expires_at"`
	MaxClicks      optionalInt  `json:"max_clicks"`
	RedirectStatus optionalInt  `json:"redirect_status"`
	ForwardQuery   *bool        `json:"forward_query"`
	AllowIndexing  *bool        `json:"allow_indexing"`
}

func (s *Server) listLinks(c *gin.Context) {
	query := store.NormalizeQuery(c.Query("q"))
	page := intQuery(c, "page", 1, 1, 1_000_000)
	perPage := intQuery(c, "per_page", 20, 1, 100)
	domainID := intQuery(c, "domain_id", 0, 0, 1_000_000_000)

	links, total, err := s.store.ListLinks(c.Request.Context(), query, int64(domainID), perPage, (page-1)*perPage)
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":    links,
		"total":    total,
		"page":     page,
		"per_page": perPage,
	})
}

func (s *Server) createLink(c *gin.Context) {
	var req createLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, "请求内容格式不正确")
		return
	}

	if req.DomainID < 1 {
		jsonError(c, http.StatusBadRequest, "请选择域名")
		return
	}
	target, err := validateTargetURL(req.URL)
	if err != nil {
		jsonError(c, http.StatusBadRequest, err.Error())
		return
	}
	title, err := validateTitle(req.Title)
	if err != nil {
		jsonError(c, http.StatusBadRequest, err.Error())
		return
	}
	tags, err := validateTags(req.Tags)
	if err != nil {
		jsonError(c, http.StatusBadRequest, err.Error())
		return
	}
	startsAt, expiresAt := normalizeTime(req.StartsAt), normalizeTime(req.ExpiresAt)
	if err := validateExpiry(expiresAt); err != nil {
		jsonError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateTimeWindow(startsAt, expiresAt); err != nil {
		jsonError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateMaxClicks(req.MaxClicks); err != nil {
		jsonError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateRedirectStatus(req.RedirectStatus); err != nil {
		jsonError(c, http.StatusBadRequest, err.Error())
		return
	}

	params := store.CreateLinkParams{
		DomainID:       req.DomainID,
		URL:            target,
		Title:          title,
		Tags:           tags,
		StartsAt:       startsAt,
		ExpiresAt:      expiresAt,
		MaxClicks:      req.MaxClicks,
		RedirectStatus: req.RedirectStatus,
		ForwardQuery:   req.ForwardQuery,
		AllowIndexing:  req.AllowIndexing,
	}

	if customCode := req.Code; customCode != "" {
		code, err := validateCustomCode(customCode)
		if err != nil {
			jsonError(c, http.StatusBadRequest, err.Error())
			return
		}
		params.Code = code
		link, err := s.store.CreateLink(c.Request.Context(), params)
		if errors.Is(err, store.ErrCodeTaken) {
			s.codeConflict(c, code)
			return
		}
		if errors.Is(err, store.ErrDomainNotFound) {
			jsonError(c, http.StatusBadRequest, "域名不存在")
			return
		}
		if err != nil {
			s.internalError(c, err)
			return
		}
		s.syncLinkCache(c.Request.Context(), link)
		c.JSON(http.StatusCreated, link)
		return
	}

	settings := s.currentSettings()
	rules := codeRules(settings)
	for range 5 {
		code, err := shortcode.Generate(rules)
		if err != nil {
			jsonError(c, http.StatusInternalServerError, "路径生成规则无效，请检查设置")
			return
		}
		params.Code = code
		link, err := s.store.CreateLink(c.Request.Context(), params)
		if errors.Is(err, store.ErrCodeTaken) {
			continue
		}
		if errors.Is(err, store.ErrDomainNotFound) {
			jsonError(c, http.StatusBadRequest, "域名不存在")
			return
		}
		if err != nil {
			s.internalError(c, err)
			return
		}
		s.syncLinkCache(c.Request.Context(), link)
		c.JSON(http.StatusCreated, link)
		return
	}
	jsonError(c, http.StatusServiceUnavailable, "生成短码失败，请重试")
}

func (s *Server) codeConflict(c *gin.Context, code string) {
	message := "短码与现有短链冲突"
	existing, err := s.store.GetLinkByCode(c.Request.Context(), code)
	if err == nil {
		message = fmt.Sprintf("短码 /%s 已被 %s 使用", existing.Code, existing.DomainHost)
	}
	jsonError(c, http.StatusForbidden, message)
}

func (s *Server) updateLink(c *gin.Context) {
	linkID, err := parseIDParam(c)
	if err != nil {
		jsonError(c, http.StatusBadRequest, "短链 ID 不正确")
		return
	}

	var req updateLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, "请求内容格式不正确")
		return
	}

	link, err := s.store.GetLinkByID(c.Request.Context(), linkID)
	if errors.Is(err, store.ErrNotFound) {
		jsonError(c, http.StatusNotFound, "短链不存在")
		return
	}
	if err != nil {
		s.internalError(c, err)
		return
	}

	domainID := link.DomainID
	if req.DomainID != nil {
		if *req.DomainID < 1 {
			jsonError(c, http.StatusBadRequest, "请选择域名")
			return
		}
		domainID = *req.DomainID
	}

	code := link.Code
	if req.Code != nil {
		code, err = validateCustomCode(*req.Code)
		if err != nil {
			jsonError(c, http.StatusBadRequest, err.Error())
			return
		}
	}

	target := link.URL
	if req.URL != nil {
		target, err = validateTargetURL(*req.URL)
		if err != nil {
			jsonError(c, http.StatusBadRequest, err.Error())
			return
		}
	}
	title := link.Title
	if req.Title != nil {
		title, err = validateTitle(*req.Title)
		if err != nil {
			jsonError(c, http.StatusBadRequest, err.Error())
			return
		}
	}
	tags := link.Tags
	if req.Tags != nil {
		tags, err = validateTags(*req.Tags)
		if err != nil {
			jsonError(c, http.StatusBadRequest, err.Error())
			return
		}
	}
	startsAt, expiresAt := link.StartsAt, link.ExpiresAt
	if req.StartsAt.Set {
		startsAt = normalizeTime(req.StartsAt.Value)
	}
	if req.ExpiresAt.Set {
		expiresAt = normalizeTime(req.ExpiresAt.Value)
		if err := validateExpiry(expiresAt); err != nil {
			jsonError(c, http.StatusBadRequest, err.Error())
			return
		}
	}
	if err := validateTimeWindow(startsAt, expiresAt); err != nil {
		jsonError(c, http.StatusBadRequest, err.Error())
		return
	}

	maxClicks := link.MaxClicks
	if req.MaxClicks.Set {
		maxClicks = req.MaxClicks.Value
		if err := validateMaxClicks(maxClicks); err != nil {
			jsonError(c, http.StatusBadRequest, err.Error())
			return
		}
	}
	redirectStatus := link.RedirectStatus
	if req.RedirectStatus.Set {
		if req.RedirectStatus.Value == nil {
			redirectStatus = nil
		} else {
			value := int(*req.RedirectStatus.Value)
			redirectStatus = &value
			if err := validateRedirectStatus(redirectStatus); err != nil {
				jsonError(c, http.StatusBadRequest, err.Error())
				return
			}
		}
	}
	forwardQuery := link.ForwardQuery
	if req.ForwardQuery != nil {
		forwardQuery = *req.ForwardQuery
	}
	allowIndexing := link.AllowIndexing
	if req.AllowIndexing != nil {
		allowIndexing = *req.AllowIndexing
	}

	if link.Code != code {
		if err := s.cache.Delete(c.Request.Context(), link.Code); err != nil {
			s.logger.Warn("evict old link code from cache failed", "code", link.Code, "error", err)
		}
	}

	updated, err := s.store.UpdateLink(c.Request.Context(), linkID, store.UpdateLinkParams{
		DomainID:       domainID,
		Code:           code,
		URL:            target,
		Title:          title,
		Tags:           tags,
		StartsAt:       startsAt,
		ExpiresAt:      expiresAt,
		MaxClicks:      maxClicks,
		RedirectStatus: redirectStatus,
		ForwardQuery:   forwardQuery,
		AllowIndexing:  allowIndexing,
	})
	if errors.Is(err, store.ErrNotFound) {
		jsonError(c, http.StatusNotFound, "短链不存在")
		return
	}
	if errors.Is(err, store.ErrDomainNotFound) {
		jsonError(c, http.StatusBadRequest, "域名不存在")
		return
	}
	if errors.Is(err, store.ErrCodeTaken) {
		s.codeConflict(c, code)
		return
	}
	if err != nil {
		s.internalError(c, err)
		return
	}

	if link.Code != updated.Code {
		// A request can repopulate the old key between the pre-update eviction
		// and the database update. Remove it again before caching the new code.
		if err := s.cache.Delete(c.Request.Context(), link.Code); err != nil {
			s.logger.Warn("evict renamed link cache after update failed", "code", link.Code, "error", err)
		}
	}
	s.syncLinkCache(c.Request.Context(), updated)
	c.JSON(http.StatusOK, updated)
}

func (s *Server) deleteLink(c *gin.Context) {
	linkID, err := parseIDParam(c)
	if err != nil {
		jsonError(c, http.StatusBadRequest, "短链 ID 不正确")
		return
	}

	link, err := s.store.GetLinkByID(c.Request.Context(), linkID)
	if errors.Is(err, store.ErrNotFound) {
		jsonError(c, http.StatusNotFound, "短链不存在")
		return
	}
	if err != nil {
		s.internalError(c, err)
		return
	}

	if err := s.cache.Delete(c.Request.Context(), link.Code); err != nil {
		s.logger.Warn("evict link cache before delete failed", "code", link.Code, "error", err)
	}
	code, err := s.store.DeleteLink(c.Request.Context(), linkID)
	if errors.Is(err, store.ErrNotFound) {
		jsonError(c, http.StatusNotFound, "短链不存在")
		return
	}
	if err != nil {
		s.internalError(c, err)
		return
	}
	if err := s.cache.Delete(c.Request.Context(), code); err != nil {
		s.logger.Warn("evict deleted link failed", "code", code, "error", err)
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) syncLinkCache(ctx context.Context, link store.Link) {
	// Remove the previous rule first. If the following SET fails, the redirect
	// falls back to PostgreSQL instead of keeping the old target until the
	// entry's TTL expires.
	if err := s.cache.Delete(ctx, link.Code); err != nil {
		s.logger.Warn("evict link cache before mutation failed", "code", link.Code, "error", err)
	}
	// Click-limited links stay out of Redis so the limit can be enforced
	// synchronously at redirect time.
	if link.MaxClicks != nil || !linkActive(link) {
		return
	}
	ttl := cache.LinkTTL(link.ExpiresAt, time.Now())
	if ttl <= 0 {
		return
	}
	snapshot := snapshotFromLink(link, s.currentSettings())
	if err := s.cache.Set(ctx, link.Code, snapshot, ttl); err != nil {
		s.logger.Warn("cache link after mutation failed", "code", link.Code, "error", err)
		if derr := s.cache.Delete(ctx, link.Code); derr != nil {
			s.logger.Warn("evict link cache after write failure failed", "code", link.Code, "error", derr)
		}
	}
}

func codeRules(settings store.Settings) shortcode.Rules {
	return shortcode.Rules{
		MinLength: settings.CodeMinLength,
		MaxLength: settings.CodeMaxLength,
		Digits:    settings.CodeDigits,
		Uppercase: settings.CodeUppercase,
		Lowercase: settings.CodeLowercase,
		Filter:    settings.CodeFilter,
	}
}

func parseIDParam(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}

func intQuery(c *gin.Context, key string, fallback, min, max int) int {
	value, err := strconv.Atoi(c.Query(key))
	if err != nil || value < min {
		return fallback
	}
	if value > max {
		return max
	}
	return value
}
