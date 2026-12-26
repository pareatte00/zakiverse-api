package checkinplan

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
	code.DbConstraintForeignKey,
}

// @Uri
type deleteOneUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Response 200
// @Summary Delete a check-in plan
// @Description A plan somebody has claimed cannot be deleted; deactivate it instead.
// @Tag Admin / Check-in plan
func (h Handler) DeleteOne(c *gin.Context) {
	var uri deleteOneUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	if codeErr := h.service.CheckInPlan.DeleteOne(c.Request.Context(), uuid.MustParse(uri.ID)); !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, nil)
}
