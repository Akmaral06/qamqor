package pagination

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 100
)

type Params struct {
	Page     int
	PageSize int
	Sort     string
	Search   string
}

func FromQuery(c *gin.Context, allowedSort map[string]string, defaultSort string) Params {
	page, _ := strconv.Atoi(c.Query("page"))
	if page < 1 {
		page = DefaultPage
	}
	pageSize, _ := strconv.Atoi(c.Query("page_size"))
	if pageSize < 1 {
		pageSize = DefaultPageSize
	}
	if pageSize > MaxPageSize {
		pageSize = MaxPageSize
	}

	sortParam := c.Query("sort")
	sort := defaultSort
	if col, ok := allowedSort[sortParam]; ok {
		sort = col
	} else if len(sortParam) > 1 && sortParam[0] == '-' {
		if col, ok := allowedSort[sortParam[1:]]; ok {
			sort = col + " DESC"
		}
	}

	return Params{
		Page:     page,
		PageSize: pageSize,
		Sort:     sort,
		Search:   c.Query("search"),
	}
}

func (p Params) Offset() int { return (p.Page - 1) * p.PageSize }
func (p Params) Limit() int  { return p.PageSize }

type Meta struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalItems int64 `json:"total_items"`
	TotalPages int   `json:"total_pages"`
}

func BuildMeta(p Params, total int64) Meta {
	totalPages := int(total) / p.PageSize
	if int(total)%p.PageSize != 0 {
		totalPages++
	}
	if totalPages < 1 {
		totalPages = 1
	}
	return Meta{Page: p.Page, PageSize: p.PageSize, TotalItems: total, TotalPages: totalPages}
}
