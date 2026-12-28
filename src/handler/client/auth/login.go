package auth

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
	code.AuthInvalidToken,
	code.AuthEmailTaken,
	code.AuthEmailNotAllowed,
	code.DbConstraintUnique,
}

// @Request
type loginRequest struct {
	TokenId string `json:"token_id" validate:"required"`
}

// @Response 200
type loginResponse struct {
	model.AccountResponse
}

// @Summary Log in with a Firebase ID token
// @Description Google only, and only emails on the whitelist. The first login creates the account.
func (h Handler) Login(c *gin.Context) {
	var request loginRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	account, codeErr := h.service.Account.LoginWithFirebase(c.Request.Context(), request.TokenId)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(loginResponse{}.FromModel(account)))
}
