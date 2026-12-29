package challenge

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ModelNotFound,
	code.InsufficientCoins,
	code.CombineNoHint,
}

// @Uri
type buyHintUri struct {
	Code string `uri:"code" validate:"required,max=64"`
}

// @Request
type buyHintRequest struct {
	// The cards chosen so far, which the hint will not name.
	CardIDs []uuid.UUID `json:"card_ids" validate:"omitempty,max=20,dive,gouuid"`
}

// @Response 200
type buyHintResponse struct {
	// All names the player knows now.
	Hints   []string `json:"hints"`
	CanHint bool     `json:"can_hint"`
	// What the player has left.
	Coin int32 `json:"coin"`
}

// @Summary Buy a hint for a set
// @Description Names one card of the set for coins. The last card is never named.
func (h Handler) BuyHint(c *gin.Context) {
	var uri buyHintUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}
	var request buyHintRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	payload, codeErr := h.service.Challenge.BuyHint(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, uri.Code, request.CardIDs)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(buyHintResponse{Hints: payload.Hints, CanHint: payload.CanHint, Coin: payload.Coin}))
}
