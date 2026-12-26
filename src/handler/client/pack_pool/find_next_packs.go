package packpool

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ModelNotFound,
}

// @Uri
type findNextPacksUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Response 200
type findNextPacksResponse []model.PackResponse

// @Summary List a pool's next packs
// @Description The packs the next rotation brings in; empty for a pool that does not rotate.
func (h Handler) FindNextPacks(c *gin.Context) {
	var uri findNextPacksUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	packs, codeErr := h.service.PackPool.FindNextPacks(c.Request.Context(), uuid.MustParse(uri.ID))
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(findNextPacksResponse(model.PackResponse{}.ListModel(packs))))
}
