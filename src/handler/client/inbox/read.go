package inbox

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Request
type readRequest struct {
	MessageIDs []uuid.UUID `json:"message_ids" validate:"required,max=100,dive,gouuid"`
}

// @Response 200
// @Summary Mark messages as read
func (h Handler) Read(c *gin.Context) {
	var request readRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	if codeErr := h.service.Inbox.Read(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, request.MessageIDs); !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp())
}
