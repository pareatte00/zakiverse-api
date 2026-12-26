package pack

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	packservice "github.com/zakiverse/zakiverse-api/src/service/pack"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.DbConstraintForeignKey,
}

// @Uri
type addCardsUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

type addCardsRequestItem struct {
	CardID string `json:"card_id" validate:"required,uuid"`
	// Chance against the pack's other cards of the same rarity; 0 or omitted is 1.
	Weight     float64 `json:"weight" validate:"omitempty,min=0"`
	IsFeatured bool    `json:"is_featured"`
	// Chance of a featured card being given before weights are considered.
	FeaturedRate *float64 `json:"featured_rate" validate:"omitempty,min=0,max=1"`
}

// @Request
type addCardsRequest struct {
	Cards []addCardsRequestItem `json:"cards" validate:"required,min=1,max=500,dive"`
}

// @Response 201
type addCardsResponse []model.PackCardResponse

// @Summary Add cards to a pack
// @Description Returns the entries that were added. A card already in the pack is skipped.
// @Tag Admin / Pack
func (h Handler) AddCards(c *gin.Context) {
	var uri addCardsUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	var request addCardsRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	params := make([]packservice.AddCardParam, len(request.Cards))
	for i, card := range request.Cards {
		params[i] = packservice.AddCardParam{
			CardID:       uuid.MustParse(card.CardID),
			Weight:       card.Weight,
			IsFeatured:   card.IsFeatured,
			FeaturedRate: card.FeaturedRate,
		}
	}

	created, codeErr := h.service.Pack.AddCards(c.Request.Context(), uuid.MustParse(uri.ID), params)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusCreated, response.NewHttp().WithPayload(addCardsResponse(model.PackCardResponse{}.ListModel(created))))
}
