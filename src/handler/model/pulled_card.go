package model

import (
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	packservice "github.com/zakiverse/zakiverse-api/src/service/pack"
)

type PulledCardLevelUpResponse struct {
	OldLevel int32 `json:"old_level"`
	NewLevel int32 `json:"new_level"`
}

type PulledCardResponse struct {
	CardID     uuid.UUID         `json:"card_id"`
	Rarity     string            `json:"rarity"`
	IsNew      bool              `json:"is_new"`
	IsPity     bool              `json:"is_pity"`
	IsFeatured bool              `json:"is_featured"`
	Name       string            `json:"name"`
	Image      string            `json:"image"`
	Config     modelx.CardConfig `json:"config"`
	TagName    string            `json:"tag_name"`
	Event      *string           `json:"event"`
	Favorite   int32             `json:"favorite"`
	Anime      CardAnimeResponse `json:"anime"`
	// Set when a duplicate levelled the card up.
	LevelUp *PulledCardLevelUpResponse `json:"level_up"`
	// Set when a duplicate of a top-level card paid coins instead.
	CoinsGained *int32 `json:"coins_gained"`
}

func (r PulledCardResponse) FromService(pulled packservice.PulledCard) PulledCardResponse {
	card := PulledCardResponse{
		CardID:     pulled.Card.CardID,
		Rarity:     pulled.Card.Card.Rarity.String(),
		IsNew:      pulled.IsNew,
		IsPity:     pulled.IsPity,
		IsFeatured: pulled.IsFeatured,
		Name:       pulled.Card.Card.Name,
		Image:      pulled.Card.Card.Image,
		Config:     pulled.Card.Card.CardConfig(),
		TagName:    pulled.Card.CardTag.Name,
		Event:      (*string)(pulled.Card.CardTag.Event),
		Favorite:   pulled.Card.Card.Favorite,
		Anime: CardAnimeResponse{
			Title:      pulled.Card.Anime.Title,
			CoverImage: pulled.Card.Anime.CoverImage,
		},
	}
	if pulled.LevelUp != nil {
		card.LevelUp = &PulledCardLevelUpResponse{OldLevel: pulled.LevelUp.OldLevel, NewLevel: pulled.LevelUp.NewLevel}
	}
	if pulled.CoinsGained > 0 {
		card.CoinsGained = &pulled.CoinsGained
	}
	return card
}

func (r PulledCardResponse) ListService(ds []packservice.PulledCard) []PulledCardResponse {
	out := make([]PulledCardResponse, len(ds))
	for i, d := range ds {
		out[i] = PulledCardResponse{}.FromService(d)
	}
	return out
}
