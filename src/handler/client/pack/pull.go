package pack

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	packservice "github.com/zakiverse/zakiverse-api/src/service/pack"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ModelNotFound,
	code.PackNotActive,
	code.BannerNotActive,
	code.PackNotInRotation,
	code.InsufficientCoins,
}

// @Uri
type pullUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Request
type pullRequest struct {
	// multi pulls the pack's cards_per_pull at once.
	Mode string `json:"mode" validate:"required,oneof=single multi"`
}

type pullResponseLevelUp struct {
	OldLevel int32 `json:"old_level"`
	NewLevel int32 `json:"new_level"`
}

type pullResponseCard struct {
	CardID     uuid.UUID               `json:"card_id"`
	Rarity     string                  `json:"rarity"`
	IsNew      bool                    `json:"is_new"`
	IsPity     bool                    `json:"is_pity"`
	IsFeatured bool                    `json:"is_featured"`
	Name       string                  `json:"name"`
	Image      string                  `json:"image"`
	Config     modelx.CardConfig       `json:"config"`
	TagName    string                  `json:"tag_name"`
	Event      *string                 `json:"event"`
	Favorite   int32                   `json:"favorite"`
	Anime      model.CardAnimeResponse `json:"anime"`
	// Set when a duplicate levelled the card up.
	LevelUp *pullResponseLevelUp `json:"level_up"`
	// Set when a duplicate of a top-level card paid coins instead.
	CoinsGained *int32 `json:"coins_gained"`
}

type pullResponseBalance struct {
	Coin       int32 `json:"coin"`
	CoinSpent  int32 `json:"coin_spent"`
	CoinGained int32 `json:"coin_gained"`
}

// @Response 200
type pullResponse struct {
	Cards   []pullResponseCard  `json:"cards"`
	Balance pullResponseBalance `json:"balance"`
}

// @Summary Pull a pack
// @Description Costs coins. A failed pull costs nothing.
func (h Handler) Pull(c *gin.Context) {
	var uri pullUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	var request pullRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	payload, codeErr := h.service.Pack.Pull(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, uuid.MustParse(uri.ID), request.Mode)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	cards := make([]pullResponseCard, len(payload.Cards))
	for i, pulled := range payload.Cards {
		cards[i] = newPullResponseCard(pulled)
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(pullResponse{
		Cards: cards,
		Balance: pullResponseBalance{
			Coin:       payload.Coin,
			CoinSpent:  payload.CoinSpent,
			CoinGained: payload.CoinGained,
		},
	}))
}

func newPullResponseCard(pulled packservice.PulledCard) pullResponseCard {
	card := pullResponseCard{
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
		Anime: model.CardAnimeResponse{
			Title:      pulled.Card.Anime.Title,
			CoverImage: pulled.Card.Anime.CoverImage,
		},
	}
	if pulled.LevelUp != nil {
		card.LevelUp = &pullResponseLevelUp{OldLevel: pulled.LevelUp.OldLevel, NewLevel: pulled.LevelUp.NewLevel}
	}
	if pulled.CoinsGained > 0 {
		card.CoinsGained = &pulled.CoinsGained
	}
	return card
}
