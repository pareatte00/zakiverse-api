package model

import (
	"time"

	"github.com/google/uuid"
	userpullhistoryrepo "github.com/zakiverse/zakiverse-api/src/repository/user_pull_history"
)

type UserPullHistoryResponse struct {
	ID         uuid.UUID         `json:"id"`
	PackID     uuid.UUID         `json:"pack_id"`
	CardID     uuid.UUID         `json:"card_id"`
	CardName   string            `json:"card_name"`
	CardImage  string            `json:"card_image"`
	TagName    string            `json:"tag_name"`
	Event      *string           `json:"event"`
	Rarity     string            `json:"rarity"`
	IsPity     bool              `json:"is_pity"`
	IsFeatured bool              `json:"is_featured"`
	IsNew      bool              `json:"is_new"`
	PulledAt   time.Time         `json:"pulled_at"`
	Anime      CardAnimeResponse `json:"anime"`
}

func (r UserPullHistoryResponse) FromModel(pull userpullhistoryrepo.Detail) UserPullHistoryResponse {
	return UserPullHistoryResponse{
		ID:         pull.ID,
		PackID:     pull.PackID,
		CardID:     pull.CardID,
		CardName:   pull.Card.Name,
		CardImage:  pull.Card.Image,
		TagName:    pull.CardTag.Name,
		Event:      (*string)(pull.CardTag.Event),
		Rarity:     pull.Rarity.String(),
		IsPity:     pull.IsPity,
		IsFeatured: pull.IsFeatured,
		IsNew:      pull.IsNew,
		PulledAt:   pull.PulledAt,
		Anime:      CardAnimeResponse{Title: pull.Anime.Title, CoverImage: pull.Anime.CoverImage},
	}
}

func (r UserPullHistoryResponse) ListModel(ds []userpullhistoryrepo.Detail) []UserPullHistoryResponse {
	out := make([]UserPullHistoryResponse, len(ds))
	for i, d := range ds {
		out[i] = UserPullHistoryResponse{}.FromModel(d)
	}
	return out
}
