package card

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/code"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.CardPrizeNothingToClaim,
}

// @Response 200
type claimPrizesResponse struct {
	// The coins the player has now.
	Coin int32 `json:"coin"`
}

// @Summary Claim every prize for cards at the top level
func (h Handler) ClaimPrizes(c *gin.Context) {
	coin, codeErr := h.service.Card.ClaimPrizes(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(claimPrizesResponse{Coin: coin}))
}
