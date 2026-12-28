package model

import (
	"github.com/google/uuid"
	userprofileservice "github.com/zakiverse/zakiverse-api/src/service/user_profile"
)

// ArtResponse is a picture or cover somebody wears.
type ArtResponse struct {
	// card:<id>, pack:<id>, or the code of one of our own.
	Code string `json:"code"`
	// null for one of our own, which the website draws.
	Image *string `json:"image"`
}

func (r ArtResponse) FromService(art *userprofileservice.Art) *ArtResponse {
	if art == nil {
		return nil
	}
	out := ArtResponse{Code: art.Code}
	if art.Image != "" {
		out.Image = &art.Image
	}
	return &out
}

type PlayerTitleResponse struct {
	Code  string `json:"code"`
	Label string `json:"label"`
	Icon  string `json:"icon"`
}

// PlayerResponse is how other players see somebody.
type PlayerResponse struct {
	// The account id.
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
	// null for who has not picked one: the website shows its own default.
	Picture *ArtResponse `json:"picture"`
	// A rarity, an event, or the code of one of our own.
	Frame string `json:"frame"`
	// null for who wears none.
	Title *PlayerTitleResponse `json:"title"`
	// The ids of their favorite cards.
	ShowcaseCardIDs []uuid.UUID `json:"showcase_card_ids"`
}

func (r PlayerResponse) FromService(look userprofileservice.Look) PlayerResponse {
	out := PlayerResponse{
		ID:              look.Account.ID,
		Username:        look.Account.Username,
		Picture:         ArtResponse{}.FromService(look.Picture),
		Frame:           look.Frame,
		ShowcaseCardIDs: append([]uuid.UUID{}, look.Profile.ShowcaseCardIDs()...),
	}
	if look.Title != nil {
		out.Title = &PlayerTitleResponse{Code: look.Title.Code, Label: look.Title.Label, Icon: look.Title.Icon}
	}
	return out
}
