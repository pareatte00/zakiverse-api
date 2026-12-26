package checkin

import (
	"net/http"

	"github.com/gin-gonic/gin"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Response 200
type findAllResponse []model.OpenCheckInPlanResponse

// @Summary List open check-in plans
// @Description The plans that can be claimed now, with where the player stands in each.
func (h Handler) FindAll(c *gin.Context) {
	plans, codeErr := h.service.CheckIn.FindAllOpen(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(findAllResponse(model.OpenCheckInPlanResponse{}.ListService(plans))))
}
