package card

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Response 200
type findPrizesResponse struct {
	// Coins for a card at the top level, by rarity.
	Prizes map[string]int `json:"prizes"`
	// Cards at the top level whose prize was not claimed.
	CardIDs []uuid.UUID `json:"card_ids"`
	// What those pay together.
	Coin int32 `json:"coin"`
}

// @Summary Prizes for cards at the top level
func (h Handler) FindPrizes(c *gin.Context) {
	payload, codeErr := h.service.Card.FindPrizes(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(findPrizesResponse{Prizes: payload.Prizes, CardIDs: payload.CardIDs, Coin: payload.Coin}))
}
