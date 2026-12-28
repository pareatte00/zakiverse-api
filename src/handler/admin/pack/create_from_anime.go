package pack

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	jetmodel "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	packservice "github.com/zakiverse/zakiverse-api/src/service/pack"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.CatalogUnavailable,
	code.ModelNotFound,
	code.ImageLinkInvalid,
	code.CardRarityDiffers,
	code.CardAlreadyExists,
	code.AnimeAlreadyExists,
	code.DbConstraintUnique,
	code.DbConstraintForeignKey,
}

type createFromAnimeRequestCard struct {
	MalID  int32  `json:"mal_id" validate:"required,min=1"`
	Rarity string `json:"rarity" validate:"required,oneof=common rare epic legendary prismatic"`
	// Replaces the MyAnimeList name on a new card, e.g. "Monkey D. Luffy" for "Luffy Monkey D.".
	Name *string `json:"name" validate:"omitempty,min=1,max=100"`
}

// @Request
type createFromAnimeRequest struct {
	AnimeMalID  int32  `json:"anime_mal_id" validate:"required,min=1"`
	Code        string `json:"code" validate:"required,pack_code"`
	Name        string `json:"name" validate:"required,max=100"`
	Description string `json:"description"`
	// Without it the pack uses the anime's cover.
	Image *string `json:"image" validate:"omitempty,max=500"`
	// Without it each pull gives 5 cards.
	CardsPerPull int32 `json:"cards_per_pull" validate:"omitempty,min=1,max=20"`
	// Without it the rates are 60 common, 25 rare, 10 epic, 4 legendary, 1 prismatic.
	Config *modelx.PackConfig           `json:"config"`
	TagID  uuid.UUID                    `json:"tag_id" validate:"required,gouuid"`
	Cards  []createFromAnimeRequestCard `json:"cards" validate:"required,min=1,max=100,unique=MalID,dive"`
}

// @Response 201
type createFromAnimeResponse struct {
	model.PackResponse

	CreatedCards int `json:"created_cards"`
	ReusedCards  int `json:"reused_cards"`
}

// @Summary Create a pack from an anime
// @Description Creates the pack and its missing cards together, or nothing. Plan the pack first and send the cards the admin agreed to. Names, pictures and favorites come from MyAnimeList; a character that already has a card with this tag reuses it. The pack is in no pool, so players cannot open it yet.
// @Tag Admin / Pack
func (h Handler) CreateFromAnime(c *gin.Context) {
	var request createFromAnimeRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	cards := make([]packservice.AnimeCardParam, len(request.Cards))
	for i, card := range request.Cards {
		cards[i] = packservice.AnimeCardParam{MalID: card.MalID, Rarity: jetmodel.CardRarity(card.Rarity), Name: card.Name}
	}
	created, codeErr := h.service.Pack.CreateFromAnime(c.Request.Context(), packservice.CreateFromAnimeParam{
		AnimeMalID:   request.AnimeMalID,
		Code:         request.Code,
		Name:         request.Name,
		Description:  request.Description,
		Image:        request.Image,
		CardsPerPull: request.CardsPerPull,
		Config:       request.Config,
		TagID:        request.TagID,
		Cards:        cards,
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusCreated, response.NewHttp().WithPayload(createFromAnimeResponse{
		PackResponse: model.PackResponse{}.FromModel(created.Pack),
		CreatedCards: created.CreatedCards,
		ReusedCards:  created.ReusedCards,
	}))
}
