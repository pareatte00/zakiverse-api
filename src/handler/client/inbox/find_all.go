package inbox

import (
	"net/http"

	"github.com/gin-gonic/gin"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Response 200
type findAllResponse []model.InboxMessageResponse

// @Summary List my inbox
// @Description News, gifts and new packs of the last 30 days, newest first.
func (h Handler) FindAll(c *gin.Context) {
	messages, codeErr := h.service.Inbox.FindAll(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(findAllResponse(model.InboxMessageResponse{}.ListService(messages, h.config.Game))))
}
