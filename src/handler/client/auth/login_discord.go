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
	code.AccountDiscordAuthFailed,
	code.AuthEmailTaken,
	code.DbConstraintUnique,
}

// @Request
type loginDiscordRequest struct {
	Code string `json:"code" validate:"required"`
}

// @Response 200
type loginDiscordResponse struct {
	CustomTokenId string                `json:"custom_token_id"`
	Account       model.AccountResponse `json:"account"`
}

// @Summary Log in with Discord
// @Description Trades a Discord OAuth code for a Firebase custom token, which the client signs in to Firebase with. The first login creates the account.
func (h Handler) LoginDiscord(c *gin.Context) {
	var request loginDiscordRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	payload, codeErr := h.service.Account.LoginWithDiscord(c.Request.Context(), request.Code)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(loginDiscordResponse{
		CustomTokenId: payload.CustomTokenId,
		Account:       model.AccountResponse{}.FromModel(payload.Account),
	}))
}
