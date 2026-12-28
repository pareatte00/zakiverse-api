package inbox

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
	code.InboxNothingToClaim,
}

// @Request
type claimRequest struct {
	MessageIDs []uuid.UUID `json:"message_ids" validate:"required,max=100,dive,gouuid"`
}

// @Response 200
type claimResponse struct {
	Coin    int32 `json:"coin"`
	Tickets int32 `json:"tickets"`
}

// @Summary Claim gifts
// @Description Pays every gift among the messages that is not claimed yet. Answers with what the player has now.
func (h Handler) Claim(c *gin.Context) {
	var request claimRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	payload, codeErr := h.service.Inbox.Claim(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, request.MessageIDs)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(claimResponse{Coin: payload.Coin, Tickets: payload.Tickets}))
}
