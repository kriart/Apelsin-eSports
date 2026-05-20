package web

type paginatedResponse[T any] struct {
	Data []T            `json:"data"`
	Meta paginationMeta `json:"meta"`
}

type resourceResponse[T any] struct {
	Data T `json:"data"`
}

type paginationMeta struct {
	Page       int `json:"page"`
	PerPage    int `json:"perPage"`
	Total      int `json:"total"`
	TotalPages int `json:"totalPages"`
}
