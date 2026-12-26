package checkinplan

import (
	"context"
	"time"

	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	checkinplanrepo "github.com/zakiverse/zakiverse-api/src/repository/check_in_plan"
	pgerror "github.com/zakiverse/zakiverse-api/src/repository/pg_error"
	"github.com/zakiverse/zakiverse-api/util/trace"
	"github.com/zakiverse/zakiverse-api/util/validator"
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

func (s *Service) CreateOne(ctx context.Context, param CreateOneParam) (modelx.CheckInPlan, code.I) {
	created, err := s.repository.CheckInPlan.CreateOne(ctx, checkinplanrepo.CreateOneParam{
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
	})
	if pgerror.IsUniqueViolation(err) {
		return modelx.CheckInPlan{}, code.DbConstraintUnique.Err().WithFields(validator.FieldError{
			Field:         CheckInPlan.Code.Name(),
			RejectedValue: param.Code,
		})
	}
	if err != nil {
		return modelx.CheckInPlan{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return created, code.OK()
}
