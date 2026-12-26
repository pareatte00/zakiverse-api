package mcp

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
	code.McpConnectionNotFound,
}

// @Uri
type deleteConnectionUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Response 200
// @Summary Disconnect one of my AI connections
// @Description Its tokens stop working at once; the AI client must connect again.
// @Tag Admin / MCP
func (h Handler) DeleteConnection(c *gin.Context) {
	var uri deleteConnectionUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	codeErr := h.service.McpOAuth.Disconnect(c.Request.Context(), uuid.MustParse(uri.ID), corecontext.MustGetAuthenticated(c).ID)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, nil)
}
