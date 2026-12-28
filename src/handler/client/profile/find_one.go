package profile

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/code"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ModelNotFound,
}

// @Uri
type findOneUri struct {
	// An account id or a name.
	Identifier string `uri:"identifier" validate:"required"`
}

// @Response 200
type findOneResponse struct {
	model.UserProfileResponse
}

// @Summary Get a profile
func (h Handler) FindOne(c *gin.Context) {
	var uri findOneUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	profile, codeErr := h.service.UserProfile.FindOne(c.Request.Context(), uri.Identifier)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}
	status, codeErr := h.service.Friend.FindStatus(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, profile.Account.ID)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(findOneResponse{model.UserProfileResponse{}.FromService(profile, string(status))}))
}
