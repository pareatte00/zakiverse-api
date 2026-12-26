package packpool

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	imagelink "github.com/zakiverse/zakiverse-api/src/service/image_link"
	opt "github.com/zakiverse/zakiverse-api/util/optional"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type UpdateOneParam struct {
	Name              opt.Optional[string]
	Description       opt.Optional[string]
	Image             opt.Optional[*string]
	BannerType        opt.Optional[model.BannerType]
	SortOrder         opt.Optional[int32]
	IsActive          opt.Optional[bool]
	OpenAt            opt.Optional[*time.Time]
	CloseAt           opt.Optional[*time.Time]
	ActiveCount       opt.Optional[int32]
	RotationType      opt.Optional[model.RotationType]
	RotationDay       opt.Optional[*int32]
	RotationInterval  opt.Optional[int32]
	RotationHour      opt.Optional[int32]
	RotationOrderMode opt.Optional[model.RotationOrderMode]
	PreviewDays       opt.Optional[int32]
	TimezoneOffset    opt.Optional[int32]
}

func (p UpdateOneParam) changesRotation() bool {
	return opt.IsDefined(p.RotationType) ||
		opt.IsDefined(p.RotationDay) ||
		opt.IsDefined(p.RotationInterval) ||
		opt.IsDefined(p.RotationHour) ||
		opt.IsDefined(p.TimezoneOffset)
}

func valueOr[T any](o opt.Optional[T], fallback T) T {
	if opt.IsDefined(o) {
		return o.V
	}
	return fallback
}

// UpdateOne reschedules the next rotation when any rotation field changes.
// TimezoneOffset is not stored: it says which timezone RotationHour is in.
// Switching a pool off clears an open_at that has passed, or the schedule would
// open it again.
func (s *Service) UpdateOne(ctx context.Context, id uuid.UUID, param UpdateOneParam) (modelx.PackPool, code.I) {
	patch := modelx.PackPoolPatch{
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
		PreviewDays:       param.PreviewDays,
	}
	switchedOff := opt.IsDefined(param.IsActive) && !param.IsActive.V
	if param.changesRotation() || switchedOff || opt.IsDefinedAndNotNil(param.Image) {
		current, found, err := s.repository.PackPool.FindOneById(ctx, id)
		if err != nil {
			return modelx.PackPool{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if !found {
			return modelx.PackPool{}, code.ModelNotFound.Err()
		}
		if codeErr := imagelink.Check(ctx, s.outbound.Image, "image", param.Image.V, current.Image); !codeErr.OK() {
			return modelx.PackPool{}, codeErr
		}
		now := time.Now()

		if param.changesRotation() {
			rotationType := valueOr(param.RotationType, current.RotationType)
			rotationDay := valueOr(param.RotationDay, current.RotationDay)
			if codeErr := checkRotationDay(rotationType, rotationDay); !codeErr.OK() {
				return modelx.PackPool{}, codeErr
			}
			patch.NextRotationAt = opt.Defined(nextRotationAt(
				now,
				rotationType,
				rotationDay,
				valueOr(param.RotationHour, current.RotationHour),
				param.TimezoneOffset.V,
			))
		}

		// RunSchedule opens any inactive pool whose open_at has passed.
		openAt := valueOr(param.OpenAt, current.OpenAt)
		if switchedOff && current.IsActive && openAt != nil && !openAt.After(now) {
			patch.OpenAt = opt.Defined[*time.Time](nil)
		}
	}

	updated, found, err := s.repository.PackPool.UpdateOne(ctx, id, patch)
	if err != nil {
		return modelx.PackPool{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return modelx.PackPool{}, code.ModelNotFound.Err()
	}
	return updated, code.OK()
}
