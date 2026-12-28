package challenge

import (
	"net/http"

	"github.com/gin-gonic/gin"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Response 200
type findAllResponse []model.ChallengeResponse

// @Summary List my challenges
func (h Handler) FindAll(c *gin.Context) {
	challenges, codeErr := h.service.Challenge.FindAll(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(findAllResponse(model.ChallengeResponse{}.ListService(challenges))))
}
