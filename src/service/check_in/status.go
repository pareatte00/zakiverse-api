package checkin

import (
	"time"

	modelx "github.com/zakiverse/zakiverse-api/database/model"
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

func maxReached(plan modelx.CheckInPlan, record modelx.UserCheckIn) bool {
	return plan.MaxClaims > 0 && record.ClaimCount >= plan.MaxClaims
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
	if maxReached(plan, record) {
		return status
	}
	if record.LastClaimed != nil {
		if next := record.LastClaimed.Add(interval(plan)); now.Before(next) {
			status.NextClaimAt = &next
			return status
		}
	}
	status.CanClaim = true
	return status
}
