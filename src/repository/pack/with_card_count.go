package pack

import (
	modelx "github.com/zakiverse/zakiverse-api/database/model"
)

type WithCardCount struct {
	modelx.Pack

	TotalCards int64
}
