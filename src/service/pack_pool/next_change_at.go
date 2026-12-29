package packpool

import (
	"context"
	"time"

	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// NextChangeAt is when a pool opens, closes or rotates next, or nil when none will.
func (s *Service) NextChangeAt(ctx context.Context, now time.Time) (*time.Time, error) {
	pools, err := s.repository.PackPool.FindAllUpcoming(ctx, now)
	if err != nil {
		return nil, trace.Wrap(err)
	}
	return firstChange(pools, now), nil
}

func firstChange(pools []modelx.PackPool, now time.Time) (first *time.Time) {
	for _, pool := range pools {
		for _, at := range []*time.Time{pool.OpenAt, pool.CloseAt, pool.NextRotationAt} {
			if at != nil && at.After(now) && (first == nil || at.Before(*first)) {
				first = at
			}
		}
	}
	return first
}
