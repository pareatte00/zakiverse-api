package model

import (
	"time"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
)

type AnimeResponse struct {
	ID         uuid.UUID `json:"id"`
	MalID      int32     `json:"mal_id"`
	Title      string    `json:"title"`
	Synopsis   string    `json:"synopsis"`
	CoverImage *string   `json:"cover_image"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (r AnimeResponse) FromModel(anime modelx.Anime) AnimeResponse {
	return AnimeResponse{
		ID:         anime.ID,
		MalID:      anime.MalID,
		Title:      anime.Title,
		Synopsis:   anime.Synopsis,
		CoverImage: anime.CoverImage,
		CreatedAt:  anime.CreatedAt,
		UpdatedAt:  anime.UpdatedAt,
	}
}

func (r AnimeResponse) ListModel(ds []modelx.Anime) []AnimeResponse {
	out := make([]AnimeResponse, len(ds))
	for i, d := range ds {
		out[i] = AnimeResponse{}.FromModel(d)
	}
	return out
}
