package account

import (
	"net/http"

	"github.com/gin-gonic/gin"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Response 200
type meResponse struct {
	model.AccountResponse
}

// @Summary Get the current account
func (h Handler) Me(c *gin.Context) {
	account, codeErr := h.service.Account.FindOneById(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(meResponse{}.FromModel(account)))
}
