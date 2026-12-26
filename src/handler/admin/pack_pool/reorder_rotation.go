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
type reorderRotationUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Request
type reorderRotationRequest struct {
	IDs []uuid.UUID `json:"ids" validate:"required,min=1,max=500,unique,dive,gouuid"`
}

// @Response 200
// @Summary Reorder a pool's rotation
// @Description Sets each pack's rotation_order to its position in ids, which must list every pack in the pool.
// @Tag Admin / Pack pool
func (h Handler) ReorderRotation(c *gin.Context) {
	var uri reorderRotationUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	var request reorderRotationRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	if codeErr := h.service.PackPool.ReorderRotation(c.Request.Context(), uuid.MustParse(uri.ID), request.IDs); !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, nil)
}
