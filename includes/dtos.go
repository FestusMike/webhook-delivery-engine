package includes

type APIResponseWrapper struct {
	Success bool                `json:"success"`
	Code    ResponseCode        `json:"code"`
	Message string              `json:"message"`
	Data    any                 `json:"data"`
	Errors  map[string][]string `json:"errors"`
	Meta    *ResponseMeta       `json:"meta,omitempty"`
}

type ResponseMeta struct {
	Pagination *PaginationMetadata `json:"pagination,omitempty"`
}

type PaginationMetadata struct {
	Page        int64 `json:"page"`
	PageSize    int64 `json:"page_size"`
	TotalPages  int64 `json:"total_pages"`
	TotalItems  int64 `json:"total_items"`
	HasNext     bool  `json:"has_next"`
	HasPrevious bool  `json:"has_previous"`

	// Offset is for the database query, so it is excluded from the JSON response.
	Offset int64 `json:"-"`
}
