package server

import (
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/Yeqingky/golinks/internal/geoip"
	"github.com/Yeqingky/golinks/internal/store"
	"github.com/gin-gonic/gin"
)

type geoStatusResponse struct {
	Configured bool       `json:"configured"`
	Filename   string     `json:"filename"`
	UploadedAt *time.Time `json:"uploaded_at"`
}

func (s *Server) geoStatus(c *gin.Context) {
	geo, err := s.store.GeoDatabaseStatus(c.Request.Context())
	if errors.Is(err, store.ErrNoGeoDatabase) {
		c.JSON(http.StatusOK, geoStatusResponse{Configured: false})
		return
	}
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, geoStatusResponse{
		Configured: true,
		Filename:   geo.Filename,
		UploadedAt: &geo.UploadedAt,
	})
}

func (s *Server) uploadGeo(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		jsonError(c, http.StatusBadRequest, "请选择 mmdb 文件")
		return
	}
	if file.Size > maxGeoDBUploadBytes {
		jsonError(c, http.StatusBadRequest, "mmdb 文件过大")
		return
	}
	filename := filepath.Base(file.Filename)
	if !strings.EqualFold(filepath.Ext(filename), ".mmdb") {
		jsonError(c, http.StatusBadRequest, "仅支持 .mmdb 文件")
		return
	}

	source, err := file.Open()
	if err != nil {
		s.internalError(c, err)
		return
	}
	defer source.Close()
	data, err := io.ReadAll(io.LimitReader(source, maxGeoDBUploadBytes+1))
	if err != nil {
		jsonError(c, http.StatusBadRequest, "读取 mmdb 文件失败")
		return
	}
	if len(data) > maxGeoDBUploadBytes {
		jsonError(c, http.StatusBadRequest, "mmdb 文件过大")
		return
	}
	if err := geoip.Validate(data); err != nil {
		jsonError(c, http.StatusBadRequest, "无效的 mmdb 文件")
		return
	}
	if s.geo == nil {
		jsonError(c, http.StatusInternalServerError, "GeoIP 服务不可用")
		return
	}

	saved, err := s.store.SaveGeoDatabase(c.Request.Context(), filename, data)
	if err != nil {
		s.internalError(c, err)
		return
	}
	if err := s.geo.LoadBytes(data); err != nil {
		s.internalError(c, err)
		return
	}
	if err := s.store.ResetClickGeo(c.Request.Context()); err != nil {
		s.logger.Warn("reset click geolocation failed", "error", err)
	}
	if s.backfill != nil {
		s.backfill.Trigger()
	}
	c.JSON(http.StatusOK, geoStatusResponse{
		Configured: true,
		Filename:   saved.Filename,
		UploadedAt: &saved.UploadedAt,
	})
}

func (s *Server) stats(c *gin.Context) {
	rangeName := c.DefaultQuery("range", "30d")
	since, err := statsSince(rangeName)
	if err != nil {
		jsonError(c, http.StatusBadRequest, err.Error())
		return
	}

	links, countries, err := s.store.Rankings(c.Request.Context(), since, 10)
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"range":          rangeName,
		"links":          links,
		"countries":      countries,
		"geo_configured": s.geo != nil && s.geo.HasDatabase(),
	})
}

func statsSince(rangeName string) (*time.Time, error) {
	now := time.Now()
	var since time.Time
	switch rangeName {
	case "all":
		return nil, nil
	case "24h":
		since = now.Add(-24 * time.Hour)
	case "7d":
		since = now.Add(-7 * 24 * time.Hour)
	case "30d":
		since = now.Add(-30 * 24 * time.Hour)
	default:
		return nil, errors.New("统计范围不正确")
	}
	return &since, nil
}
