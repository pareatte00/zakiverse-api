package pack

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	packservice "github.com/zakiverse/zakiverse-api/src/service/pack"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Query
type findAllQuery struct {
	model.PaginationQuery

	Search  *string `form:"search" validate:"omitempty,max=100"`
	PoolID  *string `form:"pool_id" validate:"omitempty,uuid"`                                                                              // the packs of this pool
	Event   *string `form:"event" validate:"omitempty,oneof=new_year chinese_new_year valentine songkran halloween loy_krathong christmas"` // packs with at least one card of the event
	IsEvent *bool   `form:"is_event"`                                                                                                       // true for packs with any event card, false for the rest
	IsOpen  bool    `form:"is_open"`                                                                                                        // only packs that can be opened now
}

type findAllResponseItem struct {
	model.PackSummaryResponse

	OwnedCards int64 `json:"owned_cards"` // how many of the pack's cards the player has
}

// @Pagination
// @Response 200
type findAllResponse []findAllResponseItem

// @Summary List packs
func (h Handler) FindAll(c *gin.Context) {
	var query findAllQuery
	if !binder.ShouldBindQuery(c, &query) {
		return
	}

	find := h.service.Pack.FindAll
	if query.IsOpen {
		find = h.service.Pack.FindAllOpen
	}
	payload, codeErr := find(c.Request.Context(), packservice.FindAllParam{
		Pagination: query.Pagination(),
		Search:     query.Search,
		Event:      query.Event,
		PoolID:     binder.UUIDPtr(query.PoolID),
		IsEvent:    query.IsEvent,
		InPool:     true,
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	packIDs := make([]uuid.UUID, len(payload.Data))
	for i, pack := range payload.Data {
		packIDs[i] = pack.ID
	}
	owned, codeErr := h.service.Pack.CountOwned(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, packIDs)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	out := make(findAllResponse, len(payload.Data))
	for i, pack := range (model.PackSummaryResponse{}).ListModel(payload.Data, h.config.Game) {
		out[i] = findAllResponseItem{PackSummaryResponse: pack, OwnedCards: owned[pack.ID]}
	}

	response.Http(c, http.StatusOK, response.NewHttp().
		WithPayload(out).
		WithMeta(payload.Pagination.Response()))
}
