package model

import "github.com/zakiverse/zakiverse-api/core/pagination"

type PaginationQuery struct {
	Page     int64 `form:"page" validate:"omitempty,gte=1"`
	PageSize int64 `form:"page_size" validate:"omitempty,gte=1,lte=100"`
}

func (m PaginationQuery) Pagination() pagination.Param {
	return pagination.New().SetPage(m.Page).SetPageSize(m.PageSize)
}
