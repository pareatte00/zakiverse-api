package packpool

import (
	"context"
	"time"

	"github.com/zakiverse/zakiverse-api/core/activity"
	"github.com/zakiverse/zakiverse-api/core/cst"
	"github.com/zakiverse/zakiverse-api/logger"
)

type Service interface {
	RunSchedule(ctx context.Context, now time.Time) error
	NextChangeAt(ctx context.Context, now time.Time) (*time.Time, error)
}

type Scheduler struct {
	service  Service
	activity *activity.Tracker
	now      func() time.Time
	nextAt   *time.Time
}

func NewScheduler(service Service, activity *activity.Tracker) *Scheduler {
	return &Scheduler{service: service, activity: activity, now: time.Now}
}

// Run leaves the database alone while nobody uses the API and nothing is due: a
// free database only has so many hours a month, and any query keeps it awake.
func (s *Scheduler) Run(ctx context.Context) {
	now := s.now().UTC()
	isDue := s.nextAt != nil && !s.nextAt.After(now)
	if isUsed := s.activity.Take(); !isUsed && !isDue {
		return
	}

	err := s.service.RunSchedule(ctx, now)
	if err != nil {
		logger.Error("Pack pool schedule failed", logger.Field(cst.LoggerKeyError, err))
	}
	next, nextErr := s.service.NextChangeAt(ctx, now)
	if nextErr != nil {
		logger.Error("Pack pool next change failed", logger.Field(cst.LoggerKeyError, nextErr))
	}
	if err != nil || nextErr != nil {
		// Try again in a minute
		s.activity.Mark()
		return
	}
	s.nextAt = next
}
