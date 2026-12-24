package includes

import (
	"errors"
	"math"
	"net/url"
	"strconv"
)

const (
	DefaultPageSize int64 = 20
	MaxPageSize     int64 = 100
)

func ParsePagination(query url.Values) (*ResponseMeta, map[string][]string) {
	page, pageSize := int64(1), int64(0)
	validationErrors := map[string][]string{}
	if query.Has("page") {
		var err error
		page, err = strconv.ParseInt(query.Get("page"), 10, 64)
		if err != nil || page < 1 {
			validationErrors["page"] = []string{"Page must be a positive integer."}
		}
	}
	if query.Has("page_size") {
		var err error
		pageSize, err = strconv.ParseInt(query.Get("page_size"), 10, 64)
		if err != nil || pageSize < 0 {
			validationErrors["page_size"] = []string{"Page size must be a non-negative integer."}
		}
	}
	if len(validationErrors) > 0 {
		return nil, validationErrors
	}
	meta, err := BuildPagination(page, pageSize, 0)
	if err != nil {
		return nil, map[string][]string{"page": {err.Error()}}
	}
	return meta, nil
}

func BuildPagination(page, pageSize, totalItems int64) (*ResponseMeta, error) {
	if page < 1 {
		return nil, errors.New("page must be a positive integer")
	}
	if pageSize < 0 {
		return nil, errors.New("page_size must be a non-negative integer")
	}
	if totalItems < 0 {
		return nil, errors.New("total_items cannot be negative")
	}
	if pageSize == 0 {
		pageSize = DefaultPageSize
	} else if pageSize > MaxPageSize {
		pageSize = MaxPageSize
	}
	if page-1 > math.MaxInt64/pageSize {
		return nil, errors.New("page is too large")
	}

	totalPages := totalItems / pageSize
	if totalItems%pageSize != 0 {
		totalPages++
	}

	return &ResponseMeta{
		Pagination: &PaginationMetadata{
			Page:        page,
			PageSize:    pageSize,
			TotalPages:  totalPages,
			TotalItems:  totalItems,
			HasNext:     page < totalPages,
			HasPrevious: page > 1 && totalPages > 0,
			Offset:      (page - 1) * pageSize,
		},
	}, nil
}
