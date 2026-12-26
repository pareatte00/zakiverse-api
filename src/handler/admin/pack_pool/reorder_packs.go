package packpool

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
	code.HttpBadRequest,
}

// @Uri
type reorderPacksUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Request
type reorderPacksRequest struct {
	IDs []uuid.UUID `json:"ids" validate:"required,min=1,max=500,unique,dive,gouuid"`
}

// @Response 200
// @Summary Reorder a pool's packs
// @Description Sets each pack's sort_order to its position in ids, which must list every pack in the pool.
// @Tag Admin / Pack pool
func (h Handler) ReorderPacks(c *gin.Context) {
	var uri reorderPacksUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	var request reorderPacksRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	if codeErr := h.service.PackPool.ReorderPacks(c.Request.Context(), uuid.MustParse(uri.ID), request.IDs); !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, nil)
}
