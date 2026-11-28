package server

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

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
