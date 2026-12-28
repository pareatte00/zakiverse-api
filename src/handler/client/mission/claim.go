package mission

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
	code.MissionNotDone,
	code.MissionAlreadyClaimed,
}

// @Uri
type claimUri struct {
	Code string `uri:"code" validate:"required,max=30"`
}

// @Response 200
type claimResponse struct {
	Mission model.MissionResponse     `json:"mission"`
	Balance model.UserBalanceResponse `json:"balance"`
}

// @Summary Claim a mission reward
func (h Handler) Claim(c *gin.Context) {
	var uri claimUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	payload, codeErr := h.service.Mission.Claim(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, uri.Code)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(claimResponse{
		Mission: model.MissionResponse{}.FromService(payload.Mission),
		Balance: model.UserBalanceResponse{}.FromModel(payload.Balance),
	}))
}
