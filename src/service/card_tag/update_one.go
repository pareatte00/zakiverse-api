package cardtag

import (
	"context"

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
	Name  opt.Optional[string]
	Event opt.Optional[*model.CardEvent]
}

func (s *Service) UpdateOne(ctx context.Context, id uuid.UUID, param UpdateOneParam) (modelx.CardTag, code.I) {
	patch := modelx.CardTagPatch{Event: param.Event}
	if opt.IsDefined(param.Name) {
		patch.Name = opt.Defined(normalizeName(param.Name.V))
	}

	updated, found, err := s.repository.CardTag.UpdateOne(ctx, id, patch)
	if pgerror.IsUniqueViolation(err) {
		return modelx.CardTag{}, code.DbConstraintUnique.Err().WithFields(validator.FieldError{
			Field:         CardTag.Name.Name(),
			RejectedValue: patch.Name.V,
		})
	}
	if err != nil {
		return modelx.CardTag{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return modelx.CardTag{}, code.ModelNotFound.Err()
	}
	return updated, code.OK()
}
