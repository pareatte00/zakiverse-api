package checkin

import (
	"time"

	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/util/gameday"
)

type Status struct {
	CanClaim    bool
	NextClaimAt *time.Time
	Streak      int32
	ClaimCount  int32
}

func interval(plan modelx.CheckInPlan) time.Duration {
	return time.Duration(plan.Interval) * time.Second
}

// nextClaimAt is when a claim made at last can be followed by another. A
// daily_reset plan opens with each game day, whatever its interval; the other
// plans count from the claim itself.
func nextClaimAt(plan modelx.CheckInPlan, last time.Time) time.Time {
	if plan.ResetPolicy == model.CheckInResetPolicy_DailyReset {
		return gameday.End(last)
	}
	return last.Add(interval(plan))
}

// maxReached never ends a streak plan: there max_claims is the length of one
// round, and nextStreak starts the next.
func maxReached(plan modelx.CheckInPlan, record modelx.UserCheckIn) bool {
	return plan.Type != model.CheckInType_Streak && plan.MaxClaims > 0 && record.ClaimCount >= plan.MaxClaims
}

// streakBroken tells whether the last claim is too old for the next one to
// carry the streak on.
func streakBroken(plan modelx.CheckInPlan, record modelx.UserCheckIn, now time.Time) bool {
	if record.LastClaimed == nil {
		return true
	}
	next := nextClaimAt(plan, *record.LastClaimed)
	if plan.ResetPolicy == model.CheckInResetPolicy_DailyReset {
		return !now.Before(gameday.End(next))
	}
	return now.After(next.Add(interval(plan)))
}

func isOpen(plan modelx.CheckInPlan, now time.Time) bool {
	if !plan.IsActive {
		return false
	}
	if plan.StartsAt != nil && now.Before(*plan.StartsAt) {
		return false
	}
	return plan.EndsAt == nil || now.Before(*plan.EndsAt)
}

func computeStatus(plan modelx.CheckInPlan, record modelx.UserCheckIn, now time.Time) Status {
	status := Status{Streak: record.Streak, ClaimCount: record.ClaimCount}
	if plan.Type == model.CheckInType_Streak && streakBroken(plan, record, now) {
		status.Streak = 0
	}
	if maxReached(plan, record) {
		return status
	}
	if record.LastClaimed != nil {
		if next := nextClaimAt(plan, *record.LastClaimed); now.Before(next) {
			status.NextClaimAt = &next
			return status
		}
	}
	status.CanClaim = true
	return status
}
