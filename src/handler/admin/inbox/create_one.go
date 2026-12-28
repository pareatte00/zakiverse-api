package inbox

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	inboxservice "github.com/zakiverse/zakiverse-api/src/service/inbox"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.InboxUnknownPlayer,
}

// @Request
type createOneRequest struct {
	// The name of the player who gets it. Leave it out to send it to everybody.
	Username *string `json:"username" validate:"omitempty,max=50"`
	Title    string  `json:"title" validate:"required,max=80"`
	Body     string  `json:"body" validate:"omitempty,max=500"`
	// With coins or Echo tickets it is a gift to claim, without it is news.
	Coin       int32 `json:"coin" validate:"min=0,max=100000"`
	EchoTicket int32 `json:"echo_ticket" validate:"min=0,max=100"`
	// The gift cannot be claimed after this. Leave it out to keep it for 30 days.
	ExpiresAt *time.Time `json:"expires_at"`
}

// @Response 201
type createOneResponse struct {
	model.AdminInboxMessageResponse
}

// @Summary Send news or a gift
// @Description Puts a message in the inbox of one player or of everybody. Players pick up the coins and Echo tickets themselves.
// @Tag Admin / Inbox
func (h Handler) CreateOne(c *gin.Context) {
	var request createOneRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	message, codeErr := h.service.Inbox.SendOne(c.Request.Context(), inboxservice.SendOneParam{
		Username:   request.Username,
		Title:      request.Title,
		Body:       request.Body,
		Coin:       request.Coin,
		EchoTicket: request.EchoTicket,
		ExpiresAt:  request.ExpiresAt,
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	payload := createOneResponse{model.AdminInboxMessageResponse{}.FromModel(message)}
	payload.Username = request.Username
	response.Http(c, http.StatusCreated, response.NewHttp().WithPayload(payload))
}
