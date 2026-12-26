package model

import "github.com/zakiverse/zakiverse-api/core/sort"

type SortQuery struct {
	SortBy        string `form:"sort_by"`
	SortDirection string `form:"sort_direction" validate:"omitempty,oneof=asc desc"`
}

func (m SortQuery) Sort() sort.Param {
	return sort.New().SetBy(m.SortBy).SetDirection(sort.Direction(m.SortDirection))
}
