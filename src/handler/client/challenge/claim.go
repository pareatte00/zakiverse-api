package challenge

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/code"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ChallengeNothingToClaim,
}

// @Request
type claimRequest struct {
	Codes []string `json:"codes" validate:"required,max=1000,dive,max=64"`
}

// @Response 200
type claimResponse struct {
	// The challenges that were paid.
	Codes   []string `json:"codes"`
	Coin    int32    `json:"coin"`
	Tickets int32    `json:"tickets"`
}

// @Summary Claim rewards of challenges
// @Description Pays every one that is done and not claimed yet. Answers with what the player has now.
func (h Handler) Claim(c *gin.Context) {
	var request claimRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	payload, codeErr := h.service.Challenge.Claim(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, request.Codes)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(claimResponse{Codes: payload.Codes, Coin: payload.Coin, Tickets: payload.Tickets}))
}
