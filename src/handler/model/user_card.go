package model

import (
	"time"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
)

type UserCardResponse struct {
	ID         uuid.UUID `json:"id"`
	AccountID  uuid.UUID `json:"account_id"`
	CardID     uuid.UUID `json:"card_id"`
	Level      int32     `json:"level"`
	ObtainedAt time.Time `json:"obtained_at"`
}

func (r UserCardResponse) FromModel(card modelx.UserCard) UserCardResponse {
	return UserCardResponse{
		ID:         card.ID,
		AccountID:  card.UserID,
		CardID:     card.CardID,
		Level:      card.Level,
		ObtainedAt: card.ObtainedAt,
	}
}

func (r UserCardResponse) ListModel(ds []modelx.UserCard) []UserCardResponse {
	out := make([]UserCardResponse, len(ds))
	for i, d := range ds {
		out[i] = UserCardResponse{}.FromModel(d)
	}
	return out
}
