package packpool

import (
	"context"
	"time"

	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CreateOneParam struct {
	Name              string
	Description       string
	Image             *string
	BannerType        model.BannerType
	SortOrder         int32
	IsActive          bool
	OpenAt            *time.Time
	CloseAt           *time.Time
	ActiveCount       int32
	RotationType      model.RotationType
	RotationDay       *int32
	RotationInterval  int32
	RotationHour      int32
	RotationOrderMode model.RotationOrderMode
	NextRotationAt    *time.Time
	PreviewDays       int32
}

func (r *Repository) CreateOne(ctx context.Context, param CreateOneParam) (row modelx.PackPool, err error) {
	stmt := PackPool.INSERT(
		PackPool.Name,
		PackPool.Description,
		PackPool.Image,
		PackPool.BannerType,
		PackPool.SortOrder,
		PackPool.IsActive,
		PackPool.OpenAt,
		PackPool.CloseAt,
		PackPool.ActiveCount,
		PackPool.RotationType,
		PackPool.RotationDay,
		PackPool.RotationInterval,
		PackPool.RotationHour,
		PackPool.RotationOrderMode,
		PackPool.NextRotationAt,
		PackPool.PreviewDays,
	).MODEL(model.PackPool{
		Name:              param.Name,
		Description:       param.Description,
		Image:             param.Image,
		BannerType:        param.BannerType,
		SortOrder:         param.SortOrder,
		IsActive:          param.IsActive,
		OpenAt:            param.OpenAt,
		CloseAt:           param.CloseAt,
		ActiveCount:       param.ActiveCount,
		RotationType:      param.RotationType,
		RotationDay:       param.RotationDay,
		RotationInterval:  param.RotationInterval,
		RotationHour:      param.RotationHour,
		RotationOrderMode: param.RotationOrderMode,
		NextRotationAt:    param.NextRotationAt,
		PreviewDays:       param.PreviewDays,
	}).RETURNING(PackPool.AllColumns)

	if err := stmt.QueryContext(ctx, r.db, &row); err != nil {
		return row, trace.Wrap(err)
	}
	return row, nil
}
