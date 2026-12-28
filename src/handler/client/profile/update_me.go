package profile

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	friendservice "github.com/zakiverse/zakiverse-api/src/service/friend"
	userprofileservice "github.com/zakiverse/zakiverse-api/src/service/user_profile"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ProfileNameTaken,
	code.ProfileNameInvalid,
	code.ProfileBioTooLong,
	code.ProfileLookNotOwned,
	code.ShowcaseTooMany,
	code.ShowcaseCardNotOwned,
}

// @Request
type updateMeRequest struct {
	// 3 to 20 letters or numbers. Nobody else can have it.
	Username string `json:"username" validate:"omitempty,max=50"`
	Bio      string `json:"bio" validate:"omitempty,max=500"`
	// Up to 3 owned cards, in order. The same card may take more than one spot.
	ShowcaseCardIDs []uuid.UUID `json:"showcase_card_ids" validate:"omitempty,dive,gouuid"`
	// card:<id> of an owned card, or own-picture-<challenge>. null goes back to the default.
	Picture *string `json:"picture" validate:"omitempty,max=100"`
	// card:<id>, pack:<id> of an opened pack, or own-cover-<challenge>.
	Cover *string `json:"cover" validate:"omitempty,max=100"`
	// A rarity or event the player has a card of, or own-frame-<challenge>.
	Frame *string `json:"frame" validate:"omitempty,max=100"`
	// The code of a challenge that is done.
	Title *string `json:"title" validate:"omitempty,max=64"`
}

// @Response 200
type updateMeResponse struct {
	model.UserProfileResponse
}

// @Summary Change my profile
// @Description Changes only the fields that are sent.
func (h Handler) UpdateMe(c *gin.Context) {
	var request updateMeRequest
	if !binder.ShouldBindBufferedJson(c, &request) {
		return
	}

	profile, codeErr := h.service.UserProfile.UpdateOne(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, userprofileservice.UpdateOneParam{
		Name:     binder.JsonOpt(c, "username", request.Username),
		Bio:      binder.JsonOpt(c, "bio", request.Bio),
		Showcase: binder.JsonOpt(c, "showcase_card_ids", request.ShowcaseCardIDs),
		Picture:  binder.JsonOpt(c, "picture", request.Picture),
		Cover:    binder.JsonOpt(c, "cover", request.Cover),
		Frame:    binder.JsonOpt(c, "frame", request.Frame),
		Title:    binder.JsonOpt(c, "title", request.Title),
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(updateMeResponse{model.UserProfileResponse{}.FromService(profile, string(friendservice.StatusNone))}))
}
