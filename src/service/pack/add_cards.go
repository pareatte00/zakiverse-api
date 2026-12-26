package pack

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	packcardrepo "github.com/zakiverse/zakiverse-api/src/repository/pack_card"
	pgerror "github.com/zakiverse/zakiverse-api/src/repository/pg_error"
	"github.com/zakiverse/zakiverse-api/util/trace"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

type AddCardParam = packcardrepo.CreateManyParam

const defaultCardWeight = 1

// AddCards puts cards in the pack. Cards already in it are left untouched and
// are not in the result.
func (s *Service) AddCards(ctx context.Context, packID uuid.UUID, params []AddCardParam) ([]modelx.PackCard, code.I) {
	for i := range params {
		if params[i].Weight <= 0 {
			params[i].Weight = defaultCardWeight
		}
	}

	created, err := s.repository.PackCard.CreateMany(ctx, packID, params)
	if pgerror.IsFKViolation(err) {
		return nil, code.DbConstraintForeignKey.Err().WithFields(validator.FieldError{
			Field: pgerror.ReferencedTable(err),
			Rule:  "referenced",
		}).WithError(err)
	}
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return created, code.OK()
}
