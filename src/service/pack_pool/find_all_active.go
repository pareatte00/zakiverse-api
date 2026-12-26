package packpool

import (
	"context"
	"time"

	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAllActive returns the active pools with the packs each one offers now.
func (s *Service) FindAllActive(ctx context.Context) ([]WithPacks, code.I) {
	pools, err := s.repository.PackPool.FindAllActive(ctx)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	now := time.Now()
	out := make([]WithPacks, len(pools))
	for i, pool := range pools {
		packs, err := s.repository.Pack.FindAllCurrentByPool(ctx, pool.ID, pool.ActiveCount)
		if err != nil {
			return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		out[i] = WithPacks{Pool: pool, Packs: packs, HasPreview: hasPreview(pool, now)}
	}
	return out, code.OK()
}
