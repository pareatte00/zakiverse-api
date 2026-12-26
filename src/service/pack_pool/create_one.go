package packpool

import (
	"context"
	"time"

	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	packpoolrepo "github.com/zakiverse/zakiverse-api/src/repository/pack_pool"
	imagelink "github.com/zakiverse/zakiverse-api/src/service/image_link"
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
	PreviewDays       int32
	TimezoneOffset    int32
}

func (s *Service) CreateOne(ctx context.Context, param CreateOneParam) (modelx.PackPool, code.I) {
	if codeErr := checkRotationDay(param.RotationType, param.RotationDay); !codeErr.OK() {
		return modelx.PackPool{}, codeErr
	}
	if codeErr := imagelink.Check(ctx, s.outbound.Image, "image", param.Image, nil); !codeErr.OK() {
		return modelx.PackPool{}, codeErr
	}

	created, err := s.repository.PackPool.CreateOne(ctx, packpoolrepo.CreateOneParam{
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
		NextRotationAt:    nextRotationAt(time.Now(), param.RotationType, param.RotationDay, param.RotationHour, param.TimezoneOffset),
	})
	if err != nil {
		return modelx.PackPool{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return created, code.OK()
}
