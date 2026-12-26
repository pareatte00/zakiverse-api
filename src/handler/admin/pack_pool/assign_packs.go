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
}

// @Uri
type assignPacksUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Request
type assignPacksRequest struct {
	IDs []uuid.UUID `json:"ids" validate:"max=500,unique,dive,gouuid"`
}

// @Response 200
// @Summary Set a pool's packs
// @Description Packs in the pool but not in ids are taken out; an empty list empties the pool.
// @Tag Admin / Pack pool
func (h Handler) AssignPacks(c *gin.Context) {
	var uri assignPacksUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	var request assignPacksRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	if codeErr := h.service.PackPool.AssignPacks(c.Request.Context(), uuid.MustParse(uri.ID), request.IDs); !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, nil)
}
