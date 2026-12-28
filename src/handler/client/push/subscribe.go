package push

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/code"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	pushservice "github.com/zakiverse/zakiverse-api/src/service/push"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.PushUnknownService,
}

// @Request
type subscribeRequest struct {
	Endpoint string `json:"endpoint" validate:"required,url,max=1000"`
	P256dh   string `json:"p256dh" validate:"required,max=200"`
	Auth     string `json:"auth" validate:"required,max=100"`
}

// @Response 200
// @Summary Send notifications to this browser
func (h Handler) Subscribe(c *gin.Context) {
	var request subscribeRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	codeErr := h.service.Push.Subscribe(c.Request.Context(), pushservice.SubscribeParam{
		UserID:   corecontext.MustGetAuthenticated(c).ID,
		Endpoint: request.Endpoint,
		P256dh:   request.P256dh,
		Auth:     request.Auth,
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp())
}
