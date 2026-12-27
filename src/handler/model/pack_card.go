package model

import (
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	packservice "github.com/zakiverse/zakiverse-api/src/service/pack"
)

type PackCardResponse struct {
	ID           uuid.UUID `json:"id"`
	CardID       uuid.UUID `json:"card_id"`
	Weight       float64   `json:"weight"`
	IsFeatured   bool      `json:"is_featured"`
	FeaturedRate *float64  `json:"featured_rate"`
}

func (r PackCardResponse) FromModel(card modelx.PackCard) PackCardResponse {
	return PackCardResponse{
		ID:           card.ID,
		CardID:       card.CardID,
		Weight:       card.Weight,
		IsFeatured:   card.IsFeatured,
		FeaturedRate: card.FeaturedRate,
	}
}

func (r PackCardResponse) ListModel(ds []modelx.PackCard) []PackCardResponse {
	out := make([]PackCardResponse, len(ds))
	for i, d := range ds {
		out[i] = PackCardResponse{}.FromModel(d)
	}
	return out
}

// CardAnimeResponse is the little of an anime a card face shows.
type CardAnimeResponse struct {
	Title      string  `json:"title"`
	CoverImage *string `json:"cover_image"`
}

type PackCardDetailResponse struct {
	PackCardResponse

	Name    string            `json:"name"`
	Image   string            `json:"image"`
	TagName string            `json:"tag_name"`
	Event   *string           `json:"event"`
	Rarity  string            `json:"rarity"`
	Anime   CardAnimeResponse `json:"anime"`
}

func (r PackCardDetailResponse) FromModel(card packservice.CardDetail) PackCardDetailResponse {
	return PackCardDetailResponse{
		PackCardResponse: PackCardResponse{}.FromModel(card.PackCard),
		Name:             card.Card.Name,
		Image:            card.Card.Image,
		TagName:          card.CardTag.Name,
		Event:            (*string)(card.CardTag.Event),
		Rarity:           card.Card.Rarity.String(),
		Anime:            CardAnimeResponse{Title: card.Anime.Title, CoverImage: card.Anime.CoverImage},
	}
}

func (r PackCardDetailResponse) ListModel(ds []packservice.CardDetail) []PackCardDetailResponse {
	out := make([]PackCardDetailResponse, len(ds))
	for i, d := range ds {
		out[i] = PackCardDetailResponse{}.FromModel(d)
	}
	return out
}
