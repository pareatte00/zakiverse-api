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
// closes pools, rotates the ones that are due, then tells players what opened
// and sends the gift of a release day.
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
	return errors.Join(append(errs, s.announce(ctx, now), s.sendReleaseGift(ctx, now))...)
}

func logPools(message string, pools []modelx.PackPool) {
	for _, pool := range pools {
		logger.Info(message, logger.Field("pool_id", pool.ID), logger.Field("pool", pool.Name))
	}
}

// rotate brings in the pool's next packs and schedules the rotation after this one.
// An empty pool is left due, so it rotates as soon as it has packs. A closed pool
// keeps its packs, or they would lose their turn unseen.
func (s *Service) rotate(ctx context.Context, pool modelx.PackPool, now time.Time) error {
	return s.repository.TxFunc(ctx, func(txRepo *repository.Repository) error {
		patch := modelx.PackPoolPatch{NextRotationAt: opt.Defined(rotationAfter(pool, now))}

		if pool.IsActive {
			bringIn := bringInNext
			if pool.RotationOrderMode == model.RotationOrderMode_Random {
				bringIn = bringInRandom
			}
			packs, err := bringIn(ctx, txRepo, pool, now, &patch)
			if err != nil {
				return trace.Wrap(err)
			}
			if packs == 0 {
				return nil
			}
			patch.LastRotatedAt = opt.Defined(&now)
			logger.Info("Pack pool rotated", logger.Field("pool_id", pool.ID), logger.Field("pool", pool.Name), logger.Field("packs", packs))
		}

		_, _, err := txRepo.PackPool.UpdateOne(ctx, pool.ID, patch)
		return trace.Wrap(err)
	})
}

// bringInNext activates the packs whose turn it is and returns how many.
func bringInNext(ctx context.Context, txRepo *repository.Repository, pool modelx.PackPool, now time.Time, _ *modelx.PackPoolPatch) (int, error) {
	current, err := txRepo.Pack.FindAllCurrentByPool(ctx, pool.ID, pool.ActiveCount)
	if err != nil {
		return 0, trace.Wrap(err)
	}
	// Packs offered before the pool ever rotated have no activation time yet.
	// Without one they would count as never shown and come straight back.
	currentIDs := make([]uuid.UUID, len(current))
	var unstamped []uuid.UUID
	for i, pack := range current {
		currentIDs[i] = pack.ID
		if pack.LastPoolActivatedAt == nil {
			unstamped = append(unstamped, pack.ID)
		}
	}

	packs, err := txRepo.Pack.FindAllNextByPool(ctx, pool.ID, currentIDs, pool.ActiveCount)
	if err != nil || len(packs) == 0 {
		return 0, trace.Wrap(err)
	}
	ids := make([]uuid.UUID, len(packs))
	for i, pack := range packs {
		ids[i] = pack.ID
	}

	if err := txRepo.Pack.SetPoolActivatedAt(ctx, unstamped, now.Add(-time.Microsecond)); err != nil {
		return 0, trace.Wrap(err)
	}
	return len(ids), trace.Wrap(txRepo.Pack.SetPoolActivatedAt(ctx, ids, now))
}

// bringInRandom activates packs picked by chance and returns how many.
func bringInRandom(ctx context.Context, txRepo *repository.Repository, pool modelx.PackPool, now time.Time, patch *modelx.PackPoolPatch) (int, error) {
	packs, err := txRepo.Pack.FindAllCurrentByPool(ctx, pool.ID, 0)
	if err != nil {
		return 0, trace.Wrap(err)
	}
	picked := pickRandom(packs, int(pool.ActiveCount), pool.RoundStartedAt)
	if picked.startsRound {
		patch.RoundStartedAt = opt.Defined(&now)
	}

	// Written down now, or they would count as waiting and come straight back. Before
	// all others, so none of them stays on offer.
	if err := txRepo.Pack.SetPoolActivatedAt(ctx, picked.fillers, now.Add(-2*time.Microsecond)); err != nil {
		return 0, trace.Wrap(err)
	}
	// Just before the new round, so these still have their turn in it.
	if err := txRepo.Pack.SetPoolActivatedAt(ctx, picked.lastOfRound, now.Add(-time.Microsecond)); err != nil {
		return 0, trace.Wrap(err)
	}
	if err := txRepo.Pack.SetPoolActivatedAt(ctx, picked.ids, now); err != nil {
		return 0, trace.Wrap(err)
	}
	return len(picked.lastOfRound) + len(picked.ids), nil
}

// rotationAfter is the first scheduled rotation after now. It steps from the
// scheduled time rather than from now, so a late run does not drift the schedule.
func rotationAfter(pool modelx.PackPool, now time.Time) *time.Time {
	next := pool.NextRotationAt
	for next != nil && !next.After(now) {
		pool.NextRotationAt = next
		next = stepRotation(pool)
	}
	return next
}

func stepRotation(pool modelx.PackPool) *time.Time {
	prev := pool.NextRotationAt.UTC()

	switch pool.RotationType {
	case model.RotationType_Daily:
		next := prev.AddDate(0, 0, max(int(pool.RotationInterval), 1))
		return &next
	case model.RotationType_Weekly:
		next := prev.AddDate(0, 0, max(int(pool.RotationInterval), 1)*7)
		return &next
	case model.RotationType_Monthly:
		offset := scheduledOffset(prev, pool.RotationDay, pool.RotationHour)
		local := prev.Add(offset)
		next := monthDay(local.Year(), local.Month()+1, pool.RotationDay, int(pool.RotationHour)).Add(-offset)
		return &next
	}
	return nil
}
