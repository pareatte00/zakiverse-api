package checkinplan

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	pgerror "github.com/zakiverse/zakiverse-api/src/repository/pg_error"
	opt "github.com/zakiverse/zakiverse-api/util/optional"
	"github.com/zakiverse/zakiverse-api/util/trace"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

type UpdateOneParam struct {
	Code        opt.Optional[string]
	Name        opt.Optional[string]
	Description opt.Optional[string]
	Type        opt.Optional[model.CheckInType]
	Interval    opt.Optional[int32]
	MaxClaims   opt.Optional[int32]
	Rewards     opt.Optional[string]
	ResetPolicy opt.Optional[model.CheckInResetPolicy]
	IsActive    opt.Optional[bool]
	StartsAt    opt.Optional[*time.Time]
	EndsAt      opt.Optional[*time.Time]
	SortOrder   opt.Optional[int32]
}

func (s *Service) UpdateOne(ctx context.Context, id uuid.UUID, param UpdateOneParam) (modelx.CheckInPlan, code.I) {
	patch := modelx.CheckInPlanPatch{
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
	}

	updated, found, err := s.repository.CheckInPlan.UpdateOne(ctx, id, patch)
	if pgerror.IsUniqueViolation(err) {
		return modelx.CheckInPlan{}, code.DbConstraintUnique.Err().WithFields(validator.FieldError{
			Field:         CheckInPlan.Code.Name(),
			RejectedValue: param.Code.V,
		})
	}
	if err != nil {
		return modelx.CheckInPlan{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return modelx.CheckInPlan{}, code.ModelNotFound.Err()
	}
	return updated, code.OK()
}
