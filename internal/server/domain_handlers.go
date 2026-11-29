package server

import (
	"context"
	"errors"
	"net/http"

	"github.com/Yeqingky/golinks/internal/cache"
	"github.com/Yeqingky/golinks/internal/store"
	"github.com/gin-gonic/gin"
)

type domainRequest struct {
	Host        string `json:"host"`
	BaseURL     string `json:"base_url"`
	NotFoundURL string `json:"not_found_url"`
	InvalidURL  string `json:"invalid_url"`
}

func (s *Server) listDomains(c *gin.Context) {
	domains, err := s.store.ListDomains(c.Request.Context())
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, domains)
}

func (s *Server) createDomain(c *gin.Context) {
	var req domainRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, "请求内容格式不正确")
		return
	}
	params, err := validateDomainParams(store.DomainParams{
		Host:        req.Host,
		BaseURL:     req.BaseURL,
		NotFoundURL: req.NotFoundURL,
		InvalidURL:  req.InvalidURL,
	})
	if err != nil {
		jsonError(c, http.StatusBadRequest, err.Error())
		return
	}

	domain, err := s.store.CreateDomain(c.Request.Context(), params)
	if errors.Is(err, store.ErrDomainExists) {
		jsonError(c, http.StatusConflict, "域名已存在")
		return
	}
	if err != nil {
		s.internalError(c, err)
		return
	}
	s.cacheDomain(c.Request.Context(), domain)
	c.JSON(http.StatusCreated, domain)
}

func (s *Server) updateDomain(c *gin.Context) {
	domainID, err := parseIDParam(c)
	if err != nil {
		jsonError(c, http.StatusBadRequest, "域名 ID 不正确")
		return
	}
	var req domainRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, "请求内容格式不正确")
		return
	}
	params, err := validateDomainParams(store.DomainParams{
		Host:        req.Host,
		BaseURL:     req.BaseURL,
		NotFoundURL: req.NotFoundURL,
		InvalidURL:  req.InvalidURL,
	})
	if err != nil {
		jsonError(c, http.StatusBadRequest, err.Error())
		return
	}

	existing, err := s.store.GetDomainByID(c.Request.Context(), domainID)
	if errors.Is(err, store.ErrDomainNotFound) {
		jsonError(c, http.StatusNotFound, "域名不存在")
		return
	}
	if err != nil {
		s.internalError(c, err)
		return
	}

	domain, err := s.store.UpdateDomain(c.Request.Context(), domainID, params)
	if errors.Is(err, store.ErrDomainNotFound) {
		jsonError(c, http.StatusNotFound, "域名不存在")
		return
	}
	if errors.Is(err, store.ErrDomainExists) {
		jsonError(c, http.StatusConflict, "域名已存在")
		return
	}
	if err != nil {
		s.internalError(c, err)
		return
	}
	if existing.Host != domain.Host {
		if err := s.cache.DeleteDomain(c.Request.Context(), existing.Host); err != nil {
			s.logger.Warn("evict old domain host from cache failed", "host", existing.Host, "error", err)
		}
		if err := s.cache.DeleteAll(c.Request.Context()); err != nil {
			s.logger.Warn("invalidate redirect cache after domain host update failed", "error", err)
		}
	}
	s.cacheDomain(c.Request.Context(), domain)
	c.JSON(http.StatusOK, domain)
}

func (s *Server) deleteDomain(c *gin.Context) {
	domainID, err := parseIDParam(c)
	if err != nil {
		jsonError(c, http.StatusBadRequest, "域名 ID 不正确")
		return
	}
	existing, err := s.store.GetDomainByID(c.Request.Context(), domainID)
	if errors.Is(err, store.ErrDomainNotFound) {
		jsonError(c, http.StatusNotFound, "域名不存在")
		return
	}
	if err != nil {
		s.internalError(c, err)
		return
	}

	if err := s.cache.DeleteDomain(c.Request.Context(), existing.Host); err != nil {
		s.logger.Warn("evict domain rule before delete failed", "host", existing.Host, "error", err)
	}
	host, err := s.store.DeleteDomain(c.Request.Context(), domainID)
	if errors.Is(err, store.ErrDomainNotFound) {
		jsonError(c, http.StatusNotFound, "域名不存在")
		return
	}
	if errors.Is(err, store.ErrDomainHasLinks) {
		jsonError(c, http.StatusConflict, "域名下仍有短链，无法删除")
		return
	}
	if err != nil {
		s.internalError(c, err)
		return
	}
	if err := s.cache.DeleteDomain(c.Request.Context(), host); err != nil {
		s.logger.Warn("evict deleted domain rule failed", "host", host, "error", err)
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) cacheDomain(ctx context.Context, domain store.Domain) {
	rule := cache.Domain{
		ID:          domain.ID,
		Host:        domain.Host,
		BaseURL:     domain.BaseURL,
		NotFoundURL: domain.NotFoundURL,
		InvalidURL:  domain.InvalidURL,
	}
	if err := s.cache.SetDomain(ctx, rule); err != nil {
		s.logger.Warn("cache domain rule failed", "host", domain.Host, "error", err)
	}
}
