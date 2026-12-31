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
	Rarity  *string `form:"rarity" validate:"omitempty,oneof=common rare epic legendary prismatic"`
	TagID   *string `form:"tag_id" validate:"omitempty,uuid"`
	AnimeID *string `form:"anime_id" validate:"omitempty,uuid"`
	PoolID  *string `form:"pool_id" validate:"omitempty,uuid"` // the cards in the packs of this pool
	Event   *string `form:"event" validate:"omitempty,oneof=new_year chinese_new_year valentine songkran halloween loy_krathong christmas"`
	IsEvent *bool   `form:"is_event"` // true for the cards of any event, false for the rest
	Owned   *bool   `form:"owned"`    // true for the cards the player has, false for the missing ones
}

type findAllResponsePack struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type findAllResponseItem struct {
	model.CardResponse

	IsOwned bool `json:"is_owned"`
	// null when the card is not owned.
	Level *int32                `json:"level"`
	Packs []findAllResponsePack `json:"packs"` // the packs that hold the card
}

// @Pagination
// @Response 200
type findAllResponse []findAllResponseItem

// @Summary List cards
// @Description sort_by is name (default), rarity, favorite, obtained_at or level; cards the player lacks come last in the last two.
func (h Handler) FindAll(c *gin.Context) {
	var query findAllQuery
	if !binder.ShouldBindQuery(c, &query) {
		return
	}

	userID := corecontext.MustGetAuthenticated(c).ID
	payload, codeErr := h.service.Card.FindAll(c.Request.Context(), cardservice.FindAllParam{
		Pagination: query.Pagination(),
		Sort:       query.Sort(),
		Search:     query.Search,
		Rarity:     query.Rarity,
		TagID:      binder.UUIDPtr(query.TagID),
		AnimeID:    binder.UUIDPtr(query.AnimeID),
		PoolID:     binder.UUIDPtr(query.PoolID),
		Event:      query.Event,
		IsEvent:    query.IsEvent,
		UserID:     userID,
		Owned:      query.Owned,
		InPool:     true,
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	cardIDs := make([]uuid.UUID, len(payload.Data))
	for i, card := range payload.Data {
		cardIDs[i] = card.ID
	}
	levels, codeErr := h.service.Card.FindOwnedLevels(c.Request.Context(), userID, cardIDs)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	packs, codeErr := h.service.Card.FindPacks(c.Request.Context(), cardIDs)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	out := make(findAllResponse, len(payload.Data))
	for i, card := range payload.Data {
		cardPacks := make([]findAllResponsePack, len(packs[card.ID]))
		for j, pack := range packs[card.ID] {
			cardPacks[j] = findAllResponsePack{ID: pack.ID, Name: pack.Name}
		}
		out[i] = findAllResponseItem{
			CardResponse: model.CardResponse{}.FromModel(card),
			Packs:        cardPacks,
		}
		if level, owned := levels[card.ID]; owned {
			out[i].IsOwned = true
			out[i].Level = &level
		}
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(out).WithMeta(payload.Pagination.Response()))
}
