package checkin

import (
	"time"

	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
)

const (
	rewardTypeCoin = "coin"
	// defaultCalendarCoin is what a calendar day without its own reward pays.
	defaultCalendarCoin = 10
)

// nextStreak is the streak this claim brings the player to. A streak plan keeps
// counting while each claim comes within twice the interval, and starts over
// after max_claims; every other plan just counts claims.
func nextStreak(plan modelx.CheckInPlan, record modelx.UserCheckIn, now time.Time) int32 {
	if plan.Type != model.CheckInType_Streak {
		return record.ClaimCount + 1
	}
	if record.LastClaimed == nil || now.Sub(*record.LastClaimed) > 2*interval(plan) {
		return 1
	}
	streak := record.Streak + 1
	if plan.MaxClaims > 0 && streak > plan.MaxClaims {
		return 1
	}
	return streak
}

func determineReward(plan modelx.CheckInPlan, streak, claimNumber int32) modelx.CheckInReward {
	rewards := plan.RewardList()

	switch plan.Type {
	case model.CheckInType_Recurring:
		if len(rewards) > 0 {
			return rewards[0]
		}
	case model.CheckInType_Streak:
		if reward, ok := rewardOfDay(rewards, streak); ok {
			return reward
		}
		if len(rewards) > 0 {
			return rewards[len(rewards)-1]
		}
	case model.CheckInType_Calendar:
		if reward, ok := rewardOfDay(rewards, claimNumber); ok {
			return reward
		}
		return modelx.CheckInReward{Type: rewardTypeCoin, Amount: defaultCalendarCoin}
	}

	return modelx.CheckInReward{Type: rewardTypeCoin}
}

func rewardOfDay(rewards []modelx.CheckInReward, day int32) (modelx.CheckInReward, bool) {
	for _, reward := range rewards {
		if reward.Day == day {
			return reward, true
		}
	}
	return modelx.CheckInReward{}, false
}
