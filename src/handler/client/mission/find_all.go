package mission

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Response 200
type findAllResponse struct {
	Missions []model.MissionResponse `json:"missions"`
	ResetsAt time.Time               `json:"resets_at"`
}

// @Summary List today's missions
func (h Handler) FindAll(c *gin.Context) {
	list, codeErr := h.service.Mission.FindAll(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(findAllResponse{
		Missions: model.MissionResponse{}.ListService(list.Missions),
		ResetsAt: list.ResetsAt,
	}))
}
