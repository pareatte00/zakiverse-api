package model

import (
	"time"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	packservice "github.com/zakiverse/zakiverse-api/src/service/pack"
)

type EchoPackResponse struct {
	ID           uuid.UUID `json:"id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	Image        string    `json:"image"`
	CardsPerPull int32     `json:"cards_per_pull"`
	TotalCards   int64     `json:"total_cards"`
}

type EchoCardResponse struct {
	CardID  uuid.UUID         `json:"card_id"`
	Name    string            `json:"name"`
	Image   string            `json:"image"`
	Config  modelx.CardConfig `json:"config"`
	Rarity  string            `json:"rarity"`
	TagName string            `json:"tag_name"`
	Event   *string           `json:"event"`
	Anime   CardAnimeResponse `json:"anime"`
}

type EchoResponse struct {
	ID uuid.UUID `json:"id"`
	// Who opened the pack; null for the daily ones, which the game opened for everybody.
	Username *string `json:"username"`
	IsDaily  bool    `json:"is_daily"`
	// True when it holds a legendary or prismatic card.
	IsBigPull bool               `json:"is_big_pull"`
	Pack      EchoPackResponse   `json:"pack"`
	Cards     []EchoCardResponse `json:"cards"`
	// True when the player already took a card from it.
	IsPicked  bool      `json:"is_picked"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

func (r EchoResponse) FromService(echo packservice.EchoDetail) EchoResponse {
	cards := make([]EchoCardResponse, len(echo.Cards))
	for i, card := range echo.Cards {
		cards[i] = EchoCardResponse{
			CardID:  card.CardID,
			Name:    card.Card.Name,
			Image:   card.Card.Image,
			Config:  card.Card.CardConfig(),
			Rarity:  card.Card.Rarity.String(),
			TagName: card.CardTag.Name,
			Event:   (*string)(card.CardTag.Event),
			Anime:   CardAnimeResponse{Title: card.Anime.Title, CoverImage: card.Anime.CoverImage},
		}
	}
	var username *string
	if echo.UserID != nil {
		username = &echo.Account.Username
	}
	return EchoResponse{
		ID:        echo.ID,
		Username:  username,
		IsDaily:   echo.DailyOn != nil,
		IsBigPull: echo.IsBigPull,
		Pack: EchoPackResponse{
			ID:           echo.Pack.ID,
			Code:         echo.Pack.Code,
			Name:         echo.Pack.Name,
			Image:        echo.Pack.Image,
			CardsPerPull: echo.Pack.CardsPerPull,
			TotalCards:   echo.TotalCards,
		},
		Cards:     cards,
		IsPicked:  echo.IsPicked,
		ExpiresAt: echo.ExpiresAt,
		CreatedAt: echo.CreatedAt,
	}
}

func (r EchoResponse) ListService(ds []packservice.EchoDetail) []EchoResponse {
	out := make([]EchoResponse, len(ds))
	for i, d := range ds {
		out[i] = EchoResponse{}.FromService(d)
	}
	return out
}
