package friend

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Uri
type removeOneUri struct {
	// The account id of the other player.
	ID string `uri:"id" validate:"required,uuid"`
}

// @Summary Remove a friend, or a request from or to them
func (h Handler) RemoveOne(c *gin.Context) {
	var uri removeOneUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	if codeErr := h.service.Friend.RemoveOne(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, uuid.MustParse(uri.ID)); !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp())
}
