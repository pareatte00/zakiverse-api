package push

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Request
type unsubscribeRequest struct {
	Endpoint string `json:"endpoint" validate:"required,max=1000"`
}

// @Response 200
// @Summary Stop notifications to this browser
func (h Handler) Unsubscribe(c *gin.Context) {
	var request unsubscribeRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	if codeErr := h.service.Push.Unsubscribe(c.Request.Context(), request.Endpoint); !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp())
}
