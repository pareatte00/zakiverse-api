package modelx

import (
	"encoding/json"
)

type CheckInReward struct {
	Claim  string `json:"claim,omitempty"`
	Day    int32  `json:"day,omitempty"`
	Type   string `json:"type"`
	Amount int32  `json:"amount"`
}

// RewardList decodes the rewards column; rewards that are not a list of
// CheckInReward read as none.
func (p CheckInPlan) RewardList() []CheckInReward {
	var rewards []CheckInReward
	_ = json.Unmarshal([]byte(p.Rewards), &rewards)
	return rewards
}
