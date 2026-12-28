package model

import (
	missionservice "github.com/zakiverse/zakiverse-api/src/service/mission"
)

type MissionResponse struct {
	Code     string `json:"code"`
	Goal     int32  `json:"goal"`
	Progress int32  `json:"progress"`
	// Coins.
	Reward    int32 `json:"reward"`
	IsClaimed bool  `json:"is_claimed"`
}

func (r MissionResponse) FromService(status missionservice.Status) MissionResponse {
	return MissionResponse{
		Code:      status.Code,
		Goal:      status.Goal,
		Progress:  status.Progress,
		Reward:    status.Reward,
		IsClaimed: status.IsClaimed,
	}
}

func (r MissionResponse) ListService(ds []missionservice.Status) []MissionResponse {
	out := make([]MissionResponse, len(ds))
	for i, d := range ds {
		out[i] = MissionResponse{}.FromService(d)
	}
	return out
}
