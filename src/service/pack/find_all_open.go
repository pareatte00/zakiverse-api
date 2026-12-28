package pack

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	packrepo "github.com/zakiverse/zakiverse-api/src/repository/pack"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAllOpen lists the packs the active pools offer right now, narrowed by param.
func (s *Service) FindAllOpen(ctx context.Context, param FindAllParam) (FindAllPayload, code.I) {
	packs, err := s.findCurrent(ctx)
	if err != nil {
		return FindAllPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	param.IDs = make([]uuid.UUID, len(packs))
	for i, pack := range packs {
		param.IDs[i] = pack.ID
	}
	return s.FindAll(ctx, param)
}

// findCurrent returns the packs of every active pool that can be opened now.
func (s *Service) findCurrent(ctx context.Context) (current []packrepo.WithCardCount, err error) {
	pools, err := s.repository.PackPool.FindAllActive(ctx)
	if err != nil {
		return nil, trace.Wrap(err)
	}
	for _, pool := range pools {
		packs, err := s.repository.Pack.FindAllCurrentByPool(ctx, pool.ID, pool.ActiveCount)
		if err != nil {
			return nil, trace.Wrap(err)
		}
		current = append(current, packs...)
	}
	return current, nil
}
