package echo

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ModelNotFound,
	code.EchoExpired,
	code.EchoNoTicket,
	code.EchoAlreadyPicked,
	code.EchoOwnPack,
}

// @Uri
type pickUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Request
type pickRequest struct {
	// Which of the face-down cards was tapped, from 0.
	Spot *int32 `json:"spot" validate:"omitempty,min=0,max=9"`
}

// @Response 200
type pickResponse struct {
	Card    model.PulledCardResponse `json:"card"`
	Coin    int32                    `json:"coin"`
	Tickets int32                    `json:"tickets"`
}

// @Summary Pick from an echo
// @Description Gives a copy of one of its cards at random, each as likely as the others. Costs one Echo ticket.
func (h Handler) Pick(c *gin.Context) {
	var uri pickUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	var request pickRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	payload, codeErr := h.service.Pack.PickEcho(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, uuid.MustParse(uri.ID), request.Spot)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(pickResponse{
		Card:    model.PulledCardResponse{}.FromService(payload.Card),
		Coin:    payload.Coin,
		Tickets: payload.Tickets,
	}))
}
