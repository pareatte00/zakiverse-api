package pack

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Uri
type removeCardsUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Request
type removeCardsRequest struct {
	CardIDs []uuid.UUID `json:"card_ids" validate:"required,min=1,max=500,unique,dive,gouuid"`
}

// @Response 200
// @Summary Remove cards from a pack
// @Tag Admin / Pack
func (h Handler) RemoveCards(c *gin.Context) {
	var uri removeCardsUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	var request removeCardsRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	if codeErr := h.service.Pack.RemoveCards(c.Request.Context(), uuid.MustParse(uri.ID), request.CardIDs); !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, nil)
}
