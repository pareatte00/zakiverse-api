package pack

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	packrepo "github.com/zakiverse/zakiverse-api/src/repository/pack"
	pgerror "github.com/zakiverse/zakiverse-api/src/repository/pg_error"
	"github.com/zakiverse/zakiverse-api/util/trace"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

type CreateOneParam struct {
	Code          string
	Name          string
	Description   string
	Image         string
	NameImage     *string
	CardsPerPull  int32
	SortOrder     int32
	Config        modelx.PackConfig
	PoolID        *uuid.UUID
	RotationOrder *int32
}

func (s *Service) CreateOne(ctx context.Context, param CreateOneParam) (modelx.Pack, code.I) {
	created, err := s.repository.Pack.CreateOne(ctx, packrepo.CreateOneParam{
		Code:          param.Code,
		Name:          param.Name,
		Description:   param.Description,
		Image:         param.Image,
		NameImage:     param.NameImage,
		CardsPerPull:  param.CardsPerPull,
		SortOrder:     param.SortOrder,
		Config:        param.Config.String(),
		PoolID:        param.PoolID,
		RotationOrder: param.RotationOrder,
	})
	if pgerror.IsUniqueViolation(err) {
		return modelx.Pack{}, code.DbConstraintUnique.Err().WithFields(validator.FieldError{
			Field:         Pack.Code.Name(),
			RejectedValue: param.Code,
		})
	}
	if pgerror.IsFKViolation(err) {
		return modelx.Pack{}, code.DbConstraintForeignKey.Err().WithFields(validator.FieldError{
			Field: pgerror.ReferencedTable(err),
			Rule:  "referenced",
		}).WithError(err)
	}
	if err != nil {
		return modelx.Pack{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return created, code.OK()
}
