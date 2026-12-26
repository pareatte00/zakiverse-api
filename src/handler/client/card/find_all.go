package card

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	cardservice "github.com/zakiverse/zakiverse-api/src/service/card"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Query
type findAllQuery struct {
	model.PaginationQuery
	model.SortQuery

	Search  *string `form:"search" validate:"omitempty,max=100"` // card name or anime title
	Rarity  *string `form:"rarity" validate:"omitempty,oneof=common uncommon rare epic legendary prismatic"`
	TagID   *string `form:"tag_id" validate:"omitempty,uuid"`
	AnimeID *string `form:"anime_id" validate:"omitempty,uuid"`
}

type findAllResponseItem struct {
	model.CardResponse

	IsOwned bool `json:"is_owned"`
}

// @Pagination
// @Response 200
type findAllResponse []findAllResponseItem

// @Summary List cards
// @Description sort_by is name (default), rarity or favorite.
func (h Handler) FindAll(c *gin.Context) {
	var query findAllQuery
	if !binder.ShouldBindQuery(c, &query) {
		return
	}

	payload, codeErr := h.service.Card.FindAll(c.Request.Context(), cardservice.FindAllParam{
		Pagination: query.Pagination(),
		Sort:       query.Sort(),
		Search:     query.Search,
		Rarity:     query.Rarity,
		TagID:      binder.UUIDPtr(query.TagID),
		AnimeID:    binder.UUIDPtr(query.AnimeID),
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	cardIDs := make([]uuid.UUID, len(payload.Data))
	for i, card := range payload.Data {
		cardIDs[i] = card.ID
	}
	owned, codeErr := h.service.Card.FindOwned(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, cardIDs)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	out := make(findAllResponse, len(payload.Data))
	for i, card := range payload.Data {
		out[i] = findAllResponseItem{CardResponse: model.CardResponse{}.FromModel(card), IsOwned: owned[card.ID]}
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(out).WithMeta(payload.Pagination.Response()))
}
