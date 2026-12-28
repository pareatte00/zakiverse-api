package friend

import (
	"net/http"

	"github.com/gin-gonic/gin"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Response 200
type findAllResponse []model.FriendResponse

// @Summary List friends and requests
func (h Handler) FindAll(c *gin.Context) {
	players, codeErr := h.service.Friend.FindAll(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(findAllResponse(model.FriendResponse{}.ListService(players))))
}
