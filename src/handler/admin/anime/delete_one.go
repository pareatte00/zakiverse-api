package anime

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
	code.AnimeDeleteHasCards,
}

// @Uri
type deleteOneUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Response 200
// @Summary Delete an anime
// @Description An anime that still has cards cannot be deleted.
// @Tag Admin / Anime
func (h Handler) DeleteOne(c *gin.Context) {
	var uri deleteOneUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	if codeErr := h.service.Anime.DeleteOne(c.Request.Context(), uuid.MustParse(uri.ID)); !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, nil)
}
