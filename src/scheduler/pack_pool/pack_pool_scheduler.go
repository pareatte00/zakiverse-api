package packpool

import (
	"context"
	"time"

	"github.com/zakiverse/zakiverse-api/core/cst"
	"github.com/zakiverse/zakiverse-api/logger"
	packpoolservice "github.com/zakiverse/zakiverse-api/src/service/pack_pool"
)

type Scheduler struct {
	service *packpoolservice.Service
}

func NewScheduler(service *packpoolservice.Service) *Scheduler {
	return &Scheduler{service: service}
}

func (s *Scheduler) Run(ctx context.Context) {
	if err := s.service.RunSchedule(ctx, time.Now().UTC()); err != nil {
		logger.Error("Pack pool schedule failed", logger.Field(cst.LoggerKeyError, err))
	}
}
