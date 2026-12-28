package challenge

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAll returns every challenge and how far the player is.
func (s *Service) FindAll(ctx context.Context, userID uuid.UUID) ([]Status, code.I) {
	statuses, _, err := s.findAllAt(ctx, userID, time.Now())
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return statuses, code.OK()
}

// findAllAt also returns what is saved as done.
func (s *Service) findAllAt(ctx context.Context, userID uuid.UUID, now time.Time) ([]Status, Earned, error) {
	earned, err := s.loadEarned(ctx, userID)
	if err != nil {
		return nil, nil, trace.Wrap(err)
	}
	world, err := s.loadWorld(ctx)
	if err != nil {
		return nil, nil, trace.Wrap(err)
	}
	player, err := s.loadPlayer(ctx, userID, now)
	if err != nil {
		return nil, nil, trace.Wrap(err)
	}
	return evaluate(world, player, earned, now), earned, nil
}
