package scheduler

import (
	"context"
	"time"

	"github.com/zakiverse/zakiverse-api/core/activity"
	packpooljob "github.com/zakiverse/zakiverse-api/src/scheduler/pack_pool"
	"github.com/zakiverse/zakiverse-api/src/service"
)

// Each minute: a pool's open, close and rotation times are set to the minute.
const t1m = time.Minute

func Start(ctx context.Context, service *service.Service, activity *activity.Tracker) {
	go New(t1m, packpooljob.NewScheduler(service.PackPool, activity)).Start(ctx)
}
