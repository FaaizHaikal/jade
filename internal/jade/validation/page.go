package validation

import "jade/internal/jade/dto/request"

const (
	defaultPageSize = 10
	maxPageSize     = 50
)

func NormalizePageSize(req *request.ListQuery) {
	if req.Size <= 0 {
		req.Size = defaultPageSize
	}
	if req.Size > maxPageSize {
		req.Size = maxPageSize
	}
	if req.Page <= 0 {
		req.Page = 1
	}
}
