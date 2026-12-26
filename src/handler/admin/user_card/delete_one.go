package usercard

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ModelNotFound,
}

// @Uri
type deleteOneUri struct {
	ID     string `uri:"id" validate:"required,uuid"`
	CardID string `uri:"card_id" validate:"required,uuid"`
}

// @Response 200
// @Summary Take a card from an account
// @Tag Admin / User card
func (h Handler) DeleteOne(c *gin.Context) {
	var uri deleteOneUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	if codeErr := h.service.UserCard.DeleteOne(c.Request.Context(), uuid.MustParse(uri.ID), uuid.MustParse(uri.CardID)); !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, nil)
}
