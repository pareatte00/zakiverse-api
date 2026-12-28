package profile

import (
	"net/http"

	"github.com/gin-gonic/gin"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	friendservice "github.com/zakiverse/zakiverse-api/src/service/friend"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Response 200
type meResponse struct {
	model.UserProfileResponse
}

// @Summary Get my profile
func (h Handler) Me(c *gin.Context) {
	profile, codeErr := h.service.UserProfile.FindOne(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID.String())
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(meResponse{model.UserProfileResponse{}.FromService(profile, string(friendservice.StatusNone))}))
}
