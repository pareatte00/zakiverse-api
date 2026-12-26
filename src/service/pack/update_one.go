package pack

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	pgerror "github.com/zakiverse/zakiverse-api/src/repository/pg_error"
	opt "github.com/zakiverse/zakiverse-api/util/optional"
	"github.com/zakiverse/zakiverse-api/util/trace"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

type UpdateOneParam struct {
	Code          opt.Optional[string]
	Name          opt.Optional[string]
	Description   opt.Optional[string]
	Image         opt.Optional[string]
	NameImage     opt.Optional[*string]
	CardsPerPull  opt.Optional[int32]
	SortOrder     opt.Optional[int32]
	Config        opt.Optional[modelx.PackConfig]
	PoolID        opt.Optional[*uuid.UUID]
	RotationOrder opt.Optional[*int32]
}

func (s *Service) UpdateOne(ctx context.Context, id uuid.UUID, param UpdateOneParam) (modelx.Pack, code.I) {
	patch := modelx.PackPatch{
		Code:          param.Code,
		Name:          param.Name,
		Description:   param.Description,
		Image:         param.Image,
		NameImage:     param.NameImage,
		CardsPerPull:  param.CardsPerPull,
		SortOrder:     param.SortOrder,
		PoolID:        param.PoolID,
		RotationOrder: param.RotationOrder,
	}
	if opt.IsDefined(param.Config) {
		patch.Config = opt.Defined(param.Config.V.String())
	}

	updated, found, err := s.repository.Pack.UpdateOne(ctx, id, patch)
	if pgerror.IsUniqueViolation(err) {
		return modelx.Pack{}, code.DbConstraintUnique.Err().WithFields(validator.FieldError{
			Field:         Pack.Code.Name(),
			RejectedValue: param.Code.V,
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
	if !found {
		return modelx.Pack{}, code.ModelNotFound.Err()
	}
	return updated, code.OK()
}
