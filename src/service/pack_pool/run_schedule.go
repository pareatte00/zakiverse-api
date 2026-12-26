package packpool

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/logger"
	"github.com/zakiverse/zakiverse-api/src/repository"
	opt "github.com/zakiverse/zakiverse-api/util/optional"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// RunSchedule applies everything the pools' schedules owe at now: it opens and
// closes pools, then rotates the ones that are due.
func (s *Service) RunSchedule(ctx context.Context, now time.Time) error {
	opened, err := s.repository.PackPool.ActivateDue(ctx, now)
	if err != nil {
		return trace.Wrap(err)
	}
	logPools("Pack pool opened", opened)

	closed, err := s.repository.PackPool.DeactivateExpired(ctx, now)
	if err != nil {
		return trace.Wrap(err)
	}
	logPools("Pack pool closed", closed)

	due, err := s.repository.PackPool.FindAllDueRotation(ctx, now)
	if err != nil {
		return trace.Wrap(err)
	}

	// One pool failing must not hold back the others.
	var errs []error
	for _, pool := range due {
		if err := s.rotate(ctx, pool, now); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func logPools(message string, pools []modelx.PackPool) {
	for _, pool := range pools {
		logger.Info(message, logger.Field("pool_id", pool.ID), logger.Field("pool", pool.Name))
	}
}

// rotate brings in the pool's next packs and schedules the rotation after this one.
// An empty pool is left due, so it rotates as soon as it has packs.
func (s *Service) rotate(ctx context.Context, pool modelx.PackPool, now time.Time) error {
	return s.repository.TxFunc(ctx, func(txRepo *repository.Repository) error {
		packs, err := txRepo.Pack.FindAllNextByPool(ctx, pool.ID, pool.ActiveCount)
		if err != nil {
			return trace.Wrap(err)
		}
		if len(packs) == 0 {
			return nil
		}

		ids := make([]uuid.UUID, len(packs))
		for i, pack := range packs {
			ids[i] = pack.ID
		}
		if err := txRepo.Pack.SetPoolActivatedAt(ctx, ids, now); err != nil {
			return trace.Wrap(err)
		}

		_, _, err = txRepo.PackPool.UpdateOne(ctx, pool.ID, modelx.PackPoolPatch{
			LastRotatedAt:  opt.Defined(&now),
			NextRotationAt: opt.Defined(rotationAfter(pool)),
		})
		if err != nil {
			return trace.Wrap(err)
		}
		logger.Info("Pack pool rotated", logger.Field("pool_id", pool.ID), logger.Field("pool", pool.Name), logger.Field("packs", len(packs)))
		return nil
	})
}

// rotationAfter steps from the scheduled time rather than from now, so a late run
// does not drift the schedule.
func rotationAfter(pool modelx.PackPool) *time.Time {
	if pool.NextRotationAt == nil {
		return nil
	}
	prev := pool.NextRotationAt.UTC()

	switch pool.RotationType {
	case model.RotationType_Weekly:
		next := prev.AddDate(0, 0, int(pool.RotationInterval)*7)
		return &next
	case model.RotationType_Monthly:
		next := monthDay(prev.Year(), prev.Month()+1, pool.RotationDay, prev.Hour())
		return &next
	}
	return nil
}
