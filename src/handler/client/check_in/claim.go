package checkin

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ModelNotFound,
	code.CheckInPlanInactive,
	code.CheckInTooEarly,
	code.CheckInMaxReached,
}

// @Uri
type claimUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Response 200
type claimResponse struct {
	Reward  modelx.CheckInReward        `json:"reward"`
	Status  model.CheckInStatusResponse `json:"status"`
	Balance model.UserBalanceResponse   `json:"balance"`
}

// @Summary Check in
func (h Handler) Claim(c *gin.Context) {
	var uri claimUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	payload, codeErr := h.service.CheckIn.Claim(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, uuid.MustParse(uri.ID))
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(claimResponse{
		Reward:  payload.Reward,
		Status:  model.CheckInStatusResponse{}.FromService(payload.Status),
		Balance: model.UserBalanceResponse{}.FromModel(payload.Balance),
	}))
}
