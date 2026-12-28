package model

import friendservice "github.com/zakiverse/zakiverse-api/src/service/friend"

type FriendResponse struct {
	PlayerResponse

	// none, friend, sent (they have not answered) or asked (you have not answered).
	Status string `json:"status"`
}

func (r FriendResponse) ListService(ds []friendservice.Player) []FriendResponse {
	out := make([]FriendResponse, len(ds))
	for i, d := range ds {
		out[i] = FriendResponse{PlayerResponse: PlayerResponse{}.FromService(d.Look), Status: string(d.Status)}
	}
	return out
}
