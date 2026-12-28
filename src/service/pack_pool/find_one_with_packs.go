package packpool

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	packrepo "github.com/zakiverse/zakiverse-api/src/repository/pack"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type WithPacks struct {
	Pool  modelx.PackPool
	Packs []packrepo.WithCardCount
}

// FindOneWithPacks returns the pool with every pack in it, in rotation or not.
func (s *Service) FindOneWithPacks(ctx context.Context, id uuid.UUID) (WithPacks, code.I) {
	pool, found, err := s.repository.PackPool.FindOneById(ctx, id)
	if err != nil {
		return WithPacks{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return WithPacks{}, code.ModelNotFound.Err()
	}

	packs, err := s.repository.Pack.FindAllCurrentByPool(ctx, id, 0)
	if err != nil {
		return WithPacks{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return WithPacks{Pool: pool, Packs: packs}, code.OK()
}
