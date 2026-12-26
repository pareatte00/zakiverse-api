package checkin

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type PlanStatus struct {
	Plan   modelx.CheckInPlan
	Status Status
}

// FindAllOpen returns the plans a player can take part in now, with where they
// stand in each.
func (s *Service) FindAllOpen(ctx context.Context, userID uuid.UUID) ([]PlanStatus, code.I) {
	now := time.Now()

	plans, err := s.repository.CheckInPlan.FindAllOpen(ctx, now)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	records, err := s.repository.UserCheckIn.FindAllByUser(ctx, userID)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	byPlan := make(map[uuid.UUID]modelx.UserCheckIn, len(records))
	for _, record := range records {
		byPlan[record.PlanID] = record
	}

	out := make([]PlanStatus, len(plans))
	for i, plan := range plans {
		out[i] = PlanStatus{Plan: plan, Status: computeStatus(plan, byPlan[plan.ID], now)}
	}
	return out, code.OK()
}
