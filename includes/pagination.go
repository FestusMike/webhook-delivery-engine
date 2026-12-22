package includes

import (
	"errors"
	"math"
)

const (
	DefaultPageSize int64 = 20
	MaxPageSize     int64 = 100
)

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
