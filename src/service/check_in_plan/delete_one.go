package checkinplan

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	pgerror "github.com/zakiverse/zakiverse-api/src/repository/pg_error"
	"github.com/zakiverse/zakiverse-api/util/trace"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

func (s *Service) DeleteOne(ctx context.Context, id uuid.UUID) code.I {
	rowsAffected, err := s.repository.CheckInPlan.DeleteOne(ctx, id)
	if pgerror.IsFKViolation(err) {
		return code.DbConstraintForeignKey.Err().WithFields(validator.FieldError{
			Field: pgerror.ReferencedTable(err),
			Rule:  "referenced",
		}).WithError(err)
	}
	if err != nil {
		return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if rowsAffected == 0 {
		return code.ModelNotFound.Err()
	}
	return code.OK()
}
