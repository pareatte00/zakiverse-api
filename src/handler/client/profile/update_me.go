package profile

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	userprofileservice "github.com/zakiverse/zakiverse-api/src/service/user_profile"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.DisplayNameTaken,
	code.ShowcaseTooMany,
	code.ShowcaseCardNotOwned,
}

// @Request
type updateMeRequest struct {
	DisplayName string `json:"display_name" validate:"required,min=3,max=50"`
	Bio         string `json:"bio" validate:"omitempty,max=500"`
	// Up to 6 owned cards, in display order.
	ShowcaseCards []uuid.UUID `json:"showcase_cards" validate:"omitempty,unique,dive,gouuid"`
}

// @Response 200
type updateMeResponse struct {
	model.UserProfileResponse
}

// @Summary Save my profile
// @Description Creates the profile or replaces all of it.
func (h Handler) UpdateMe(c *gin.Context) {
	var request updateMeRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	profile, codeErr := h.service.UserProfile.UpsertOne(c.Request.Context(), userprofileservice.UpsertOneParam{
		UserID:        corecontext.MustGetAuthenticated(c).ID,
		DisplayName:   request.DisplayName,
		Bio:           request.Bio,
		ShowcaseCards: request.ShowcaseCards,
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(updateMeResponse{}.FromService(profile)))
}
