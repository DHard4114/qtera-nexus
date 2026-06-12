package pagination

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type Page struct {
	Page    int    `json:"page"`
	Limit   int    `json:"limit"`
	Offset  int    `json:"-"`
	SortBy  string `json:"sort_by"`
	SortDir string `json:"sort_dir"`
	Search  string `json:"search"`
}

func FromQuery(c *gin.Context, allowedSort map[string]string, defaultSort string) Page {
	page := parsePositive(c.DefaultQuery("page", "1"), 1)
	limit := parsePositive(c.DefaultQuery("limit", "20"), 20)
	if limit > 100 {
		limit = 100
	}

	sortBy := c.DefaultQuery("sort_by", defaultSort)
	sortColumn, ok := allowedSort[sortBy]
	if !ok {
		sortBy = defaultSort
		sortColumn = allowedSort[defaultSort]
	}

	sortDir := strings.ToLower(c.DefaultQuery("sort_dir", "desc"))
	if sortDir != "asc" && sortDir != "desc" {
		sortDir = "desc"
	}

	return Page{
		Page:    page,
		Limit:   limit,
		Offset:  (page - 1) * limit,
		SortBy:  sortColumn,
		SortDir: sortDir,
		Search:  strings.TrimSpace(c.Query("search")),
	}
}

func parsePositive(value string, fallback int) int {
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 1 {
		return fallback
	}
	return parsed
}
