package mission

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/gameday"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type List struct {
	Missions []Status
	ResetsAt time.Time
}

// FindAll returns today's missions with how far the player is in each.
func (s *Service) FindAll(ctx context.Context, userID uuid.UUID) (List, code.I) {
	return s.findAllAt(ctx, userID, time.Now())
}

func (s *Service) findAllAt(ctx context.Context, userID uuid.UUID, now time.Time) (List, code.I) {
	today := gameday.Date(now)

	packs, err := s.repository.UserPullHistory.CountPacksSince(ctx, userID, gameday.Start(now))
	if err != nil {
		return List{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	picks, err := s.repository.UserEchoPick.FindAllSince(ctx, userID, today)
	if err != nil {
		return List{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	claims, err := s.repository.UserMissionClaim.FindAllByDay(ctx, userID, today)
	if err != nil {
		return List{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	claimed := make(map[string]bool, len(claims))
	for _, claim := range claims {
		claimed[claim.Mission] = true
	}
	return List{
		Missions: buildStatuses(packs, int32(len(picks)), claimed),
		ResetsAt: gameday.End(now),
	}, code.OK()
}
