package utils

import (
	"fmt"
	"math"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/parkerwinner/kor-AssetForge/constants"
	"gorm.io/gorm"
)

// ClampPageSize bounds a caller-supplied page size to the global maximum.
// Values that are zero or negative fall back to constants.DefaultPageSize and
// values above constants.MAX_PAGE_SIZE are capped, so handlers can never issue
// an unbounded query even if the pagination middleware is bypassed.
func ClampPageSize(limit int) int {
	if limit <= 0 {
		return constants.DefaultPageSize
	}
	if limit > constants.MAX_PAGE_SIZE {
		return constants.MAX_PAGE_SIZE
	}
	return limit
}

// Pagination represents the pagination parameters and metadata
type Pagination struct {
	Limit      int         `json:"limit"`
	Page       int         `json:"page"`
	Total      int64       `json:"total"`
	TotalCount int64       `json:"total_count"`
	TotalPages int         `json:"total_pages"`
	HasNext    bool        `json:"has_next"`
	HasPrev    bool        `json:"has_prev"`
	NextPage   *int        `json:"next_page,omitempty"`
	PrevPage   *int        `json:"prev_page,omitempty"`
	Links      Links       `json:"links"`
	Data       interface{} `json:"data"`
}

// Links represents HATEOAS links
type Links struct {
	Self  string `json:"self"`
	First string `json:"first"`
	Prev  string `json:"prev,omitempty"`
	Next  string `json:"next,omitempty"`
	Last  string `json:"last"`
}

// GetPaginationParams extracts page and limit from query parameters
func GetPaginationParams(c *gin.Context) (int, int) {
	limitStr := c.Query("limit")
	if limitStr == "" {
		limitStr = c.DefaultQuery("page_size", strconv.Itoa(constants.DefaultPageSize))
	}
	pageStr := c.DefaultQuery("page", "1")

	limit, _ := strconv.Atoi(limitStr)
	limit = ClampPageSize(limit)

	page, _ := strconv.Atoi(pageStr)
	if page <= 0 {
		page = 1
	}

	return page, limit
}

// Paginate applies pagination to a GORM query and returns enhanced metadata
func Paginate(db *gorm.DB, c *gin.Context, page, limit int, total *int64, value interface{}) (Pagination, error) {
	// Get total count
	if err := db.Count(total).Error; err != nil {
		return Pagination{}, err
	}

	// Apply offset and limit
	offset := (page - 1) * limit
	if err := db.Offset(offset).Limit(limit).Find(value).Error; err != nil {
		return Pagination{}, err
	}

	totalPages := int(math.Ceil(float64(*total) / float64(limit)))
	if totalPages == 0 && *total > 0 {
		totalPages = 1
	}

	basePath := c.Request.URL.Path
	baseURL := func(targetPage int) string {
		params := c.Request.URL.Query()
		params.Set("page", strconv.Itoa(targetPage))
		params.Set("limit", strconv.Itoa(limit))
		return basePath + "?" + params.Encode()
	}
	links := Links{
		Self:  baseURL(page),
		First: baseURL(1),
		Last:  baseURL(totalPages),
	}

	if page > 1 {
		links.Prev = baseURL(page - 1)
	}
	if page < totalPages {
		links.Next = baseURL(page + 1)
	}

	// Support Link header
	linkHeader := fmt.Sprintf("<%s>; rel=\"self\", <%s>; rel=\"first\", <%s>; rel=\"last\"", links.Self, links.First, links.Last)
	if links.Prev != "" {
		linkHeader += fmt.Sprintf(", <%s>; rel=\"prev\"", links.Prev)
	}
	if links.Next != "" {
		linkHeader += fmt.Sprintf(", <%s>; rel=\"next\"", links.Next)
	}
	c.Header("Link", linkHeader)

	result := Pagination{
		Limit:      limit,
		Page:       page,
		Total:      *total,
		TotalCount: *total,
		TotalPages: totalPages,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
		Links:      links,
		Data:       value,
	}
	if links.Next != "" {
		next := page + 1
		result.NextPage = &next
	}
	if links.Prev != "" {
		prev := page - 1
		result.PrevPage = &prev
	}
	return result, nil
}
