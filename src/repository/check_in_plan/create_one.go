package checkinplan

import (
	"context"
	"time"

	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CreateOneParam struct {
	Code        string
	Name        string
	Description string
	Type        model.CheckInType
	Interval    int32
	MaxClaims   int32
	Rewards     string
	ResetPolicy model.CheckInResetPolicy
	IsActive    bool
	StartsAt    *time.Time
	EndsAt      *time.Time
	SortOrder   int32
}

func (r *Repository) CreateOne(ctx context.Context, param CreateOneParam) (row modelx.CheckInPlan, err error) {
	stmt := CheckInPlan.INSERT(
		CheckInPlan.Code,
		CheckInPlan.Name,
		CheckInPlan.Description,
		CheckInPlan.Type,
		CheckInPlan.Interval,
		CheckInPlan.MaxClaims,
		CheckInPlan.Rewards,
		CheckInPlan.ResetPolicy,
		CheckInPlan.IsActive,
		CheckInPlan.StartsAt,
		CheckInPlan.EndsAt,
		CheckInPlan.SortOrder,
	).MODEL(model.CheckInPlan{
		Code:        param.Code,
		Name:        param.Name,
		Description: param.Description,
		Type:        param.Type,
		Interval:    param.Interval,
		MaxClaims:   param.MaxClaims,
		Rewards:     param.Rewards,
		ResetPolicy: param.ResetPolicy,
		IsActive:    param.IsActive,
		StartsAt:    param.StartsAt,
		EndsAt:      param.EndsAt,
		SortOrder:   param.SortOrder,
	}).RETURNING(CheckInPlan.AllColumns)

	if err := stmt.QueryContext(ctx, r.db, &row); err != nil {
		return row, trace.Wrap(err)
	}
	return row, nil
}
