package card

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	jetmodel "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	cardservice "github.com/zakiverse/zakiverse-api/src/service/card"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ImageLinkInvalid,
	code.CardAlreadyExists,
	code.AnimeAlreadyExists,
	code.ModelNotFound,
	code.DbConstraintForeignKey,
}

// @Request
type createOneRequest struct {
	MalID    int32             `json:"mal_id" validate:"required"`
	Rarity   string            `json:"rarity" validate:"required,oneof=common uncommon rare epic legendary prismatic"`
	Name     string            `json:"name" validate:"required,max=100"`
	Image    string            `json:"image" validate:"required,max=500"`
	Config   modelx.CardConfig `json:"config"`
	TagID    string            `json:"tag_id" validate:"required,uuid"`
	Favorite int32             `json:"favorite"`
	// Picks an existing anime. Without it the anime is found by anime_mal_id, or
	// created from the anime_* fields.
	AnimeID         *string `json:"anime_id" validate:"required_without=AnimeMalID,omitempty,uuid"`
	AnimeMalID      int32   `json:"anime_mal_id" validate:"required_without=AnimeID"`
	AnimeTitle      string  `json:"anime_title" validate:"omitempty,max=255"`
	AnimeSynopsis   string  `json:"anime_synopsis"`
	AnimeCoverImage *string `json:"anime_cover_image" validate:"omitempty,max=500"`
}

// @Response 201
type createOneResponse struct {
	model.CardResponse
}

// @Summary Create a card
// @Tag Admin / Card
func (h Handler) CreateOne(c *gin.Context) {
	var request createOneRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	created, codeErr := h.service.Card.CreateOne(c.Request.Context(), cardservice.CreateOneParam{
		MalID:    request.MalID,
		Rarity:   jetmodel.CardRarity(request.Rarity),
		Name:     request.Name,
		Image:    request.Image,
		Config:   request.Config,
		TagID:    uuid.MustParse(request.TagID),
		Favorite: request.Favorite,
		AnimeID:  binder.UUIDPtr(request.AnimeID),
		Anime: cardservice.AnimeParam{
			MalID:      request.AnimeMalID,
			Title:      request.AnimeTitle,
			Synopsis:   request.AnimeSynopsis,
			CoverImage: request.AnimeCoverImage,
		},
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusCreated, response.NewHttp().WithPayload(createOneResponse{}.FromModel(created)))
}
