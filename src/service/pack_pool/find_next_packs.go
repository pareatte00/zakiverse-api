package packpool

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindNextPacks returns the packs the pool's next rotation brings in; a pool
// that does not rotate has none.
func (s *Service) FindNextPacks(ctx context.Context, id uuid.UUID) ([]modelx.Pack, code.I) {
	pool, found, err := s.repository.PackPool.FindOneById(ctx, id)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return nil, code.ModelNotFound.Err()
	}
	if pool.RotationType == model.RotationType_None {
		return nil, code.OK()
	}

	packs, err := s.repository.Pack.FindAllNextByPool(ctx, id, pool.ActiveCount)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return packs, code.OK()
}
