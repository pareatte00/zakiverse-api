package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/config"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	inboxmessagerepo "github.com/zakiverse/zakiverse-api/src/repository/inbox_message"
	packrepo "github.com/zakiverse/zakiverse-api/src/repository/pack"
	inboxservice "github.com/zakiverse/zakiverse-api/src/service/inbox"
)

// InboxPackResponse is a new pack with the pool it opened in.
type InboxPackResponse struct {
	PackSummaryResponse

	PoolName *string `json:"pool_name"`
}

func (r InboxPackResponse) ListModel(ds []packrepo.WithCardCount, game config.ConfigConstantGame) []InboxPackResponse {
	out := make([]InboxPackResponse, len(ds))
	for i, pack := range (PackSummaryResponse{}).ListModel(ds, game) {
		out[i] = InboxPackResponse{PackSummaryResponse: pack, PoolName: ds[i].PoolName}
	}
	return out
}

type InboxMessageResponse struct {
	ID         uuid.UUID `json:"id"`
	Title      string    `json:"title"`
	Body       string    `json:"body"`
	Coin       int32     `json:"coin"`
	EchoTicket int32     `json:"echo_ticket"`
	// The packs that opened, for a message about new packs.
	Packs     []InboxPackResponse `json:"packs"`
	IsRead    bool                `json:"is_read"`
	IsClaimed bool                `json:"is_claimed"`
	// The gift is gone after this; null for never.
	ExpiresAt *time.Time `json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
}

func (r InboxMessageResponse) ListService(ds []inboxservice.Message, game config.ConfigConstantGame) []InboxMessageResponse {
	out := make([]InboxMessageResponse, len(ds))
	for i, d := range ds {
		out[i] = InboxMessageResponse{
			ID:         d.ID,
			Title:      d.Title,
			Body:       d.Body,
			Coin:       d.Coin,
			EchoTicket: d.EchoTicket,
			Packs:      InboxPackResponse{}.ListModel(d.Packs, game),
			IsRead:     d.ReadAt != nil,
			IsClaimed:  d.ClaimedAt != nil,
			ExpiresAt:  d.ExpiresAt,
			CreatedAt:  d.CreatedAt,
		}
	}
	return out
}

// AdminInboxMessageResponse is a message as it was sent.
type AdminInboxMessageResponse struct {
	ID uuid.UUID `json:"id"`
	// Who it went to, null for everybody.
	Username   *string     `json:"username"`
	Title      string      `json:"title"`
	Body       string      `json:"body"`
	Coin       int32       `json:"coin"`
	EchoTicket int32       `json:"echo_ticket"`
	PackIDs    []uuid.UUID `json:"pack_ids"`
	ReadCount  int64       `json:"read_count"`
	ClaimCount int64       `json:"claim_count"`
	ExpiresAt  *time.Time  `json:"expires_at"`
	CreatedAt  time.Time   `json:"created_at"`
}

func (r AdminInboxMessageResponse) FromModel(message modelx.InboxMessage) AdminInboxMessageResponse {
	out := AdminInboxMessageResponse{
		ID:         message.ID,
		Title:      message.Title,
		Body:       message.Body,
		Coin:       message.Coin,
		EchoTicket: message.EchoTicket,
		PackIDs:    []uuid.UUID{},
		ExpiresAt:  message.ExpiresAt,
		CreatedAt:  message.CreatedAt,
	}
	_ = json.Unmarshal([]byte(message.PackIds), &out.PackIDs)
	return out
}

func (r AdminInboxMessageResponse) ListModel(ds []inboxmessagerepo.Detail) []AdminInboxMessageResponse {
	out := make([]AdminInboxMessageResponse, len(ds))
	for i, d := range ds {
		out[i] = AdminInboxMessageResponse{}.FromModel(d.InboxMessage)
		out[i].ReadCount, out[i].ClaimCount = d.Reads, d.Claims
		if d.UserID != nil {
			out[i].Username = &d.Account.Username
		}
	}
	return out
}
