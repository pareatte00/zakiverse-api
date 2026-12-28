package friend

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.FriendSelf,
	code.ModelNotFound,
}

// @Uri
type addOneUri struct {
	// The account id of the other player.
	ID string `uri:"id" validate:"required,uuid"`
}

// @Summary Ask to be friends, or accept
// @Description Accepts when the other player has asked already.
func (h Handler) AddOne(c *gin.Context) {
	var uri addOneUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	if codeErr := h.service.Friend.AddOne(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, uuid.MustParse(uri.ID)); !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp())
}
