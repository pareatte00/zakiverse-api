package pack

import (
	"context"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CreateOneParam struct {
	Code          string
	Name          string
	Description   string
	Image         string
	NameImage     *string
	CardsPerPull  int32
	SortOrder     int32
	Config        string
	PoolID        *uuid.UUID
	RotationOrder *int32
}

func (r *Repository) CreateOne(ctx context.Context, param CreateOneParam) (row modelx.Pack, err error) {
	stmt := Pack.INSERT(
		Pack.Code,
		Pack.Name,
		Pack.Description,
		Pack.Image,
		Pack.NameImage,
		Pack.CardsPerPull,
		Pack.SortOrder,
		Pack.Config,
		Pack.PoolID,
		Pack.RotationOrder,
	).MODEL(model.Pack{
		Code:          param.Code,
		Name:          param.Name,
		Description:   param.Description,
		Image:         param.Image,
		NameImage:     param.NameImage,
		CardsPerPull:  param.CardsPerPull,
		SortOrder:     param.SortOrder,
		Config:        param.Config,
		PoolID:        param.PoolID,
		RotationOrder: param.RotationOrder,
	}).RETURNING(Pack.AllColumns)

	if err := stmt.QueryContext(ctx, r.db, &row); err != nil {
		return row, trace.Wrap(err)
	}
	return row, nil
}
