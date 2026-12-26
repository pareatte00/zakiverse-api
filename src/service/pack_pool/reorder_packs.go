package packpool

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/repository"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type reorderFunc func(txRepo *repository.Repository) (int64, error)

// ReorderPacks rewrites sort_order to each id's position in ids, which must be
// exactly the packs in the pool.
func (s *Service) ReorderPacks(ctx context.Context, poolID uuid.UUID, ids []uuid.UUID) code.I {
	return s.reorderPacks(ctx, poolID, ids, func(txRepo *repository.Repository) (int64, error) {
		return txRepo.Pack.Reorder(ctx, ids)
	})
}

// ReorderRotation is ReorderPacks for rotation_order, the order packs take turns in.
func (s *Service) ReorderRotation(ctx context.Context, poolID uuid.UUID, ids []uuid.UUID) code.I {
	return s.reorderPacks(ctx, poolID, ids, func(txRepo *repository.Repository) (int64, error) {
		return txRepo.Pack.ReorderRotation(ctx, ids)
	})
}

func (s *Service) reorderPacks(ctx context.Context, poolID uuid.UUID, ids []uuid.UUID, reorder reorderFunc) code.I {
	return s.repository.TxFuncCode(ctx, func(txRepo *repository.Repository) code.I {
		_, found, err := txRepo.PackPool.FindOneById(ctx, poolID)
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if !found {
			return code.ModelNotFound.Err()
		}

		existing, err := txRepo.Pack.FindAllIdsByPool(ctx, poolID)
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if codeErr := requireSameIDs(ids, existing); !codeErr.OK() {
			return codeErr
		}
		if _, err := reorder(txRepo); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		return code.OK()
	})
}
