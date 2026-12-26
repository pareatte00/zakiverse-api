package checkin

import (
	"testing"
	"time"

	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
)

var now = time.Date(2026, 1, 14, 12, 0, 0, 0, time.UTC)

func claimed(ago time.Duration, streak, count int32) modelx.UserCheckIn {
	last := now.Add(-ago)
	return modelx.UserCheckIn{LastClaimed: &last, Streak: streak, ClaimCount: count}
}

func TestComputeStatus(t *testing.T) {
	plan := modelx.CheckInPlan{Interval: 3600, MaxClaims: 3}

	if status := computeStatus(plan, modelx.UserCheckIn{}, now); !status.CanClaim {
		t.Error("a first claim is refused")
	}
	if status := computeStatus(plan, claimed(time.Hour, 1, 1), now); !status.CanClaim || status.NextClaimAt != nil {
		t.Errorf("after the interval: %+v", status)
	}
	early := computeStatus(plan, claimed(20*time.Minute, 1, 1), now)
	if early.CanClaim || early.NextClaimAt == nil || !early.NextClaimAt.Equal(now.Add(40*time.Minute)) {
		t.Errorf("before the interval: %+v", early)
	}
	if status := computeStatus(plan, claimed(20*time.Minute, 3, 3), now); status.CanClaim || status.NextClaimAt != nil {
		t.Errorf("after the last claim: %+v", status)
	}
}

func TestNextStreak(t *testing.T) {
	streak := modelx.CheckInPlan{Type: model.CheckInType_Streak, Interval: 3600}
	if got := nextStreak(streak, modelx.UserCheckIn{}, now); got != 1 {
		t.Errorf("first claim: %d", got)
	}
	if got := nextStreak(streak, claimed(2*time.Hour, 4, 9), now); got != 5 {
		t.Errorf("within the grace period: %d", got)
	}
	if got := nextStreak(streak, claimed(2*time.Hour+time.Second, 4, 9), now); got != 1 {
		t.Errorf("after the grace period: %d", got)
	}
	if got := nextStreak(modelx.CheckInPlan{Type: model.CheckInType_Calendar}, claimed(time.Hour, 4, 9), now); got != 10 {
		t.Errorf("calendar counts claims: %d", got)
	}
}

func TestDetermineReward(t *testing.T) {
	plan := modelx.CheckInPlan{Rewards: `[{"day":1,"type":"coin","amount":5},{"day":2,"type":"coin","amount":7}]`}

	cases := []struct {
		planType model.CheckInType
		streak   int32
		claim    int32
		want     int32
	}{
		{model.CheckInType_Recurring, 9, 9, 5},
		{model.CheckInType_Streak, 2, 9, 7},
		{model.CheckInType_Streak, 8, 9, 7},
		{model.CheckInType_Calendar, 9, 1, 5},
		{model.CheckInType_Calendar, 9, 8, defaultCalendarCoin},
	}
	for _, c := range cases {
		plan.Type = c.planType
		if got := determineReward(plan, c.streak, c.claim); got.Amount != c.want {
			t.Errorf("%s streak %d claim %d: got %d, want %d", c.planType, c.streak, c.claim, got.Amount, c.want)
		}
	}
}
