package model

import (
	"time"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	cardservice "github.com/zakiverse/zakiverse-api/src/service/card"
)

type CardResponse struct {
	ID        uuid.UUID         `json:"id"`
	MalID     int32             `json:"mal_id"`
	Rarity    string            `json:"rarity"`
	Name      string            `json:"name"`
	Image     string            `json:"image"`
	Config    modelx.CardConfig `json:"config"`
	TagID     uuid.UUID         `json:"tag_id"`
	TagName   string            `json:"tag_name"`
	Event     *string           `json:"event"`
	Favorite  int32             `json:"favorite"`
	Anime     AnimeResponse     `json:"anime"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

func (r CardResponse) FromModel(card cardservice.Detail) CardResponse {
	return CardResponse{
		ID:        card.ID,
		MalID:     card.MalID,
		Rarity:    card.Rarity.String(),
		Name:      card.Name,
		Image:     card.Image,
		Config:    card.CardConfig(),
		TagID:     card.TagID,
		TagName:   card.CardTag.Name,
		Event:     (*string)(card.CardTag.Event),
		Favorite:  card.Favorite,
		Anime:     AnimeResponse{}.FromModel(card.Anime),
		CreatedAt: card.CreatedAt,
		UpdatedAt: card.UpdatedAt,
	}
}

func (r CardResponse) ListModel(ds []cardservice.Detail) []CardResponse {
	out := make([]CardResponse, len(ds))
	for i, d := range ds {
		out[i] = CardResponse{}.FromModel(d)
	}
	return out
}
