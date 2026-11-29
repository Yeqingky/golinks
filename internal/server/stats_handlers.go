package server

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func (s *Server) stats(c *gin.Context) {
	rangeName := c.DefaultQuery("range", "24h")
	since, err := statsSince(rangeName, time.Now(), s.timezone)
	if err != nil {
		jsonError(c, http.StatusBadRequest, err.Error())
		return
	}

	page := intQuery(c, "page", 1, 1, 1_000_000)
	perPage := intQuery(c, "per_page", 50, 1, 200)

	refs, total, err := s.store.ListRefs(c.Request.Context(), since, perPage, (page-1)*perPage)
	if err != nil {
		s.internalError(c, err)
		return
	}
	for i := range refs {
		presentRefCountry(&refs[i])
	}
	c.JSON(http.StatusOK, gin.H{
		"range":    rangeName,
		"page":     page,
		"per_page": perPage,
		"total":    total,
		"items":    refs,
	})
}

// statsSince returns the lower bound for a stats range. Day-based ranges start
// at local midnight so grouping by natural day is stable. A nil bound means all
// time.
func statsSince(rangeName string, now time.Time, loc *time.Location) (*time.Time, error) {
	if loc == nil {
		loc = time.UTC
	}
	local := now.In(loc)
	startOfDay := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)

	var since time.Time
	switch rangeName {
	case "all":
		return nil, nil
	case "1y":
		since = startOfDay.AddDate(-1, 0, 0)
	case "30d":
		since = startOfDay.AddDate(0, 0, -29)
	case "7d":
		since = startOfDay.AddDate(0, 0, -6)
	case "24h":
		since = now.Add(-24 * time.Hour)
	default:
		return nil, errors.New("统计范围不正确")
	}
	return &since, nil
}
