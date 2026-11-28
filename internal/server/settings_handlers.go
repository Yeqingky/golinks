package server

import (
	"net/http"

	"github.com/Yeqingky/golinks/internal/clientip"
	"github.com/Yeqingky/golinks/internal/store"
	"github.com/gin-gonic/gin"
)

func (s *Server) getSettings(c *gin.Context) {
	c.JSON(http.StatusOK, s.currentSettings())
}

func (s *Server) updateSettings(c *gin.Context) {
	var raw store.Settings
	if err := c.ShouldBindJSON(&raw); err != nil {
		jsonError(c, http.StatusBadRequest, "请求内容格式不正确")
		return
	}
	settings, err := validateSettings(raw)
	if err != nil {
		jsonError(c, http.StatusBadRequest, err.Error())
		return
	}

	saved, err := s.store.UpdateSettings(c.Request.Context(), settings)
	if err != nil {
		s.internalError(c, err)
		return
	}
	s.replaceSettings(saved)
	if err := s.cache.DeleteAll(c.Request.Context()); err != nil {
		s.logger.Warn("invalidate link cache after settings update failed", "error", err)
	}
	if err := s.cache.ConfigureMemory(c.Request.Context(), saved.RedisMaxMemoryMB); err != nil {
		s.logger.Warn("apply redis memory settings failed", "error", err)
	}
	c.JSON(http.StatusOK, saved)
}

func (s *Server) ipSources(c *gin.Context) {
	c.JSON(http.StatusOK, clientip.Candidates(c.Request))
}
