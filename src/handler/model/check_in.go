package model

import (
	"time"

	checkinservice "github.com/zakiverse/zakiverse-api/src/service/check_in"
)

type CheckInStatusResponse struct {
	CanClaim    bool       `json:"can_claim"`
	NextClaimAt *time.Time `json:"next_claim_at"`
	Streak      int32      `json:"streak"`
	ClaimCount  int32      `json:"claim_count"`
}

func (r CheckInStatusResponse) FromService(status checkinservice.Status) CheckInStatusResponse {
	return CheckInStatusResponse{
		CanClaim:    status.CanClaim,
		NextClaimAt: status.NextClaimAt,
		Streak:      status.Streak,
		ClaimCount:  status.ClaimCount,
	}
}

type OpenCheckInPlanResponse struct {
	CheckInPlanResponse

	Status CheckInStatusResponse `json:"status"`
}

func (r OpenCheckInPlanResponse) ListService(ds []checkinservice.PlanStatus) []OpenCheckInPlanResponse {
	out := make([]OpenCheckInPlanResponse, len(ds))
	for i, d := range ds {
		out[i] = OpenCheckInPlanResponse{
			CheckInPlanResponse: CheckInPlanResponse{}.FromModel(d.Plan),
			Status:              CheckInStatusResponse{}.FromService(d.Status),
		}
	}
	return out
}
