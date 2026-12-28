package profile

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ModelNotFound,
}

// @Uri
type findChallengesUri struct {
	// An account id or a name.
	Identifier string `uri:"identifier" validate:"required"`
}

// @Response 200
type findChallengesResponse []model.ChallengeResponse

// @Summary List the challenges of a player
func (h Handler) FindChallenges(c *gin.Context) {
	var uri findChallengesUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	challenges, codeErr := h.service.UserProfile.FindChallenges(c.Request.Context(), uri.Identifier)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(findChallengesResponse(model.ChallengeResponse{}.ListService(challenges))))
}
