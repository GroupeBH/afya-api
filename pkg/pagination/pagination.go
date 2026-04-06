package pagination

import (
	"math"
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	defaultPage  = int64(1)
	defaultLimit = int64(20)
	maxLimit     = int64(100)
)

type Options struct {
	Page  int64
	Limit int64
	Skip  int64
}

type Meta struct {
	Page        int64 `json:"page"`
	Limit       int64 `json:"limit"`
	Total       int64 `json:"total"`
	TotalPages  int64 `json:"total_pages"`
	HasNext     bool  `json:"has_next"`
	HasPrevious bool  `json:"has_previous"`
}

func FromQuery(c *gin.Context) Options {
	page := parsePositiveInt64(c.DefaultQuery("page", "1"), defaultPage)
	limit := parsePositiveInt64(c.DefaultQuery("limit", "20"), defaultLimit)

	if limit > maxLimit {
		limit = maxLimit
	}

	return Options{
		Page:  page,
		Limit: limit,
		Skip:  (page - 1) * limit,
	}
}

func (o Options) BuildMeta(total int64) Meta {
	totalPages := int64(0)
	if total > 0 {
		totalPages = int64(math.Ceil(float64(total) / float64(o.Limit)))
	}

	return Meta{
		Page:        o.Page,
		Limit:       o.Limit,
		Total:       total,
		TotalPages:  totalPages,
		HasNext:     o.Page < totalPages,
		HasPrevious: o.Page > 1,
	}
}

func parsePositiveInt64(value string, fallback int64) int64 {
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed <= 0 {
		return fallback
	}

	return parsed
}
