package model

import (
	challengeservice "github.com/zakiverse/zakiverse-api/src/service/challenge"
)

type ChallengeResponse struct {
	Code  string `json:"code"`
	Group string `json:"group"`
	Label string `json:"label"`
	// What to do for it.
	How  string `json:"how"`
	Icon string `json:"icon"`
	// frame, cover or picture, for one that gives more than its title.
	Gives      *string `json:"gives"`
	Progress   int64   `json:"progress"`
	Goal       int64   `json:"goal"`
	Coin       int32   `json:"coin"`
	EchoTicket int32   `json:"echo_ticket"`
	IsEarned   bool    `json:"is_earned"`
	IsClaimed  bool    `json:"is_claimed"`
}

func (r ChallengeResponse) FromService(status challengeservice.Status) ChallengeResponse {
	out := ChallengeResponse{
		Code:       status.Code,
		Group:      status.Group,
		Label:      status.Label,
		How:        status.How,
		Icon:       status.Icon,
		Progress:   status.Progress,
		Goal:       status.Goal,
		Coin:       status.Coin,
		EchoTicket: status.EchoTicket,
		IsEarned:   status.IsEarned,
		IsClaimed:  status.IsClaimed,
	}
	if status.Gives != "" {
		out.Gives = &status.Gives
	}
	return out
}

func (r ChallengeResponse) ListService(ds []challengeservice.Status) []ChallengeResponse {
	out := make([]ChallengeResponse, len(ds))
	for i, d := range ds {
		out[i] = ChallengeResponse{}.FromService(d)
	}
	return out
}
