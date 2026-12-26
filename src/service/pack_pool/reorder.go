package packpool

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/src/repository"
	"github.com/zakiverse/zakiverse-api/util/trace"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

// Reorder rewrites sort_order to each id's position in ids, which must be
// exactly the pools of that banner type.
func (s *Service) Reorder(ctx context.Context, bannerType model.BannerType, ids []uuid.UUID) code.I {
	return s.repository.TxFuncCode(ctx, func(txRepo *repository.Repository) code.I {
		existing, err := txRepo.PackPool.FindAllIdsByBannerType(ctx, bannerType)
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if codeErr := requireSameIDs(ids, existing); !codeErr.OK() {
			return codeErr
		}
		if _, err := txRepo.PackPool.Reorder(ctx, ids); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		return code.OK()
	})
}

// requireSameIDs rejects a reorder that repeats, omits or adds an id: each of
// those would leave two rows sharing a position.
func requireSameIDs(ids, existing []uuid.UUID) code.I {
	remaining := make(map[uuid.UUID]struct{}, len(existing))
	for _, id := range existing {
		remaining[id] = struct{}{}
	}
	for _, id := range ids {
		if _, ok := remaining[id]; !ok {
			return incompleteIDs()
		}
		delete(remaining, id)
	}
	if len(remaining) > 0 {
		return incompleteIDs()
	}
	return code.OK()
}

func incompleteIDs() code.I {
	return code.HttpBadRequest.Err().WithFields(validator.FieldError{Field: "ids", Rule: "complete"})
}
