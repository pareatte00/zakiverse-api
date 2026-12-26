package packpool

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/repository"
	"github.com/zakiverse/zakiverse-api/util/trace"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

// AssignPacks makes ids exactly the packs in the pool: listed packs move in and
// the rest move out. An empty list empties the pool.
func (s *Service) AssignPacks(ctx context.Context, poolID uuid.UUID, ids []uuid.UUID) code.I {
	return s.repository.TxFuncCode(ctx, func(txRepo *repository.Repository) code.I {
		_, found, err := txRepo.PackPool.FindOneById(ctx, poolID)
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if !found {
			return code.ModelNotFound.Err()
		}

		affected, err := txRepo.Pack.AssignToPool(ctx, poolID, ids)
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if affected != int64(len(ids)) {
			return code.ModelNotFound.Err().WithFields(validator.FieldError{Field: "ids", Rule: "exists"})
		}
		if err := txRepo.Pack.UnassignFromPool(ctx, poolID, ids); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		return code.OK()
	})
}
