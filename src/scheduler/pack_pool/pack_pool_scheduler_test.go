package packpool

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zakiverse/zakiverse-api/core/activity"
	"github.com/zakiverse/zakiverse-api/logger"
)

type fakeService struct {
	runs   int
	nextAt *time.Time
	err    error
}

func (f *fakeService) RunSchedule(context.Context, time.Time) error {
	f.runs++
	return f.err
}

func (f *fakeService) NextChangeAt(context.Context, time.Time) (*time.Time, error) {
	return f.nextAt, nil
}

func TestRunOnlyWhenUsedOrDue(t *testing.T) {
	logger.InitLogger("development")
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	tonight, tomorrow := now.Add(time.Hour), now.Add(25*time.Hour)
	service := &fakeService{nextAt: &tonight}
	tracker := activity.New()
	s := NewScheduler(service, tracker)
	s.now = func() time.Time { return now }
	step := func(name string, want int) {
		t.Helper()
		service.runs = 0
		s.Run(context.Background())
		if service.runs != want {
			t.Fatalf("%s: ran %d times, want %d", name, service.runs, want)
		}
	}

	step("at the start", 1)
	step("nobody there", 0)
	tracker.Mark()
	step("after a request", 1)
	step("quiet again", 0)

	now, service.nextAt = tonight, &tomorrow
	step("on time", 1)
	step("already done", 0)

	now, service.err = tomorrow, errors.New("database is away")
	step("fails", 1)
	service.err, service.nextAt = nil, nil
	step("tries again", 1)
	now = now.AddDate(1, 0, 0)
	step("nothing planned", 0)
}
