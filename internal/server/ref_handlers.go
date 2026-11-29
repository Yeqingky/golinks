package server

import (
	"net/http"

	"github.com/Yeqingky/golinks/internal/store"
	"github.com/gin-gonic/gin"
)

func (s *Server) listRefs(c *gin.Context) {
	query := store.NormalizeQuery(c.Query("q"))
	domainID := intQuery(c, "domain_id", 0, 0, 1_000_000_000)
	page := intQuery(c, "page", 1, 1, 1_000_000)
	perPage := intQuery(c, "per_page", 50, 1, 200)

	refs, total, err := s.store.ListRefs(
		c.Request.Context(), query, int64(domainID), perPage, (page-1)*perPage,
	)
	if err != nil {
		s.internalError(c, err)
		return
	}
	for i := range refs {
		presentRefCountry(&refs[i])
	}
	c.JSON(http.StatusOK, gin.H{
		"q":         query,
		"domain_id": domainID,
		"page":      page,
		"per_page":  perPage,
		"total":     total,
		"items":     refs,
	})
}
