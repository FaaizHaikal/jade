package request

import (
	"jade/internal/constant"
)

type ListQuery struct {
	Filter map[string]string
	SortBy constant.SortBy
	Size   int
	Page   int
}
