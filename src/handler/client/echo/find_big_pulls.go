package echo

import (
	"net/http"

	"github.com/gin-gonic/gin"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Response 200
type findBigPullsResponse []model.EchoResponse

// @Summary List big pulls
// @Description Packs of other players with a legendary or prismatic card from the last 3 days, newest first. They can be picked from until expires_at.
func (h Handler) FindBigPulls(c *gin.Context) {
	pulls, codeErr := h.service.Pack.FindBigPulls(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(findBigPullsResponse(model.EchoResponse{}.ListService(pulls))))
}
