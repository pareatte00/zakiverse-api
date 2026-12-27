package model

import (
	"time"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
)

type CardTagResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Event     *string   `json:"event"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (r CardTagResponse) FromModel(tag modelx.CardTag) CardTagResponse {
	return CardTagResponse{
		ID:        tag.ID,
		Name:      tag.Name,
		Event:     (*string)(tag.Event),
		CreatedAt: tag.CreatedAt,
		UpdatedAt: tag.UpdatedAt,
	}
}

func (r CardTagResponse) ListModel(ds []modelx.CardTag) []CardTagResponse {
	out := make([]CardTagResponse, len(ds))
	for i, d := range ds {
		out[i] = CardTagResponse{}.FromModel(d)
	}
	return out
}
