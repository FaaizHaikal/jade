package response

type Page[T any] struct {
	Items      []T   `json:"items"`
	Size       int   `json:"size"`
	Page       int   `json:"page"`
	TotalItems int64 `json:"totalItems"`
	TotalPages int64 `json:"totalPages"`
}

func NewPage[T any](items []T, page, size int, totalItems int64) Page[T] {
	if items == nil {
		items = []T{}
		totalItems = 0
	}

	return Page[T]{
		Items:      items,
		Size:       size,
		Page:       page,
		TotalItems: totalItems,
		TotalPages: (totalItems + int64(size-1)) / int64(size),
	}
}
