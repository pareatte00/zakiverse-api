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
	code.McpRequestNotFound,
}

// @Uri
type approveRequestUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Response 200
type approveRequestResponse struct {
	// Send the browser here; it carries the one-time code back to the AI client.
	RedirectURL string `json:"redirect_url"`
}

// @Summary Approve an AI connection request
// @Description Connects the AI client to the admin MCP server as the signed-in admin, with exactly that admin's permissions.
// @Tag Admin / MCP
func (h Handler) ApproveRequest(c *gin.Context) {
	var uri approveRequestUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	redirectURL, codeErr := h.service.McpOAuth.Approve(c.Request.Context(), uuid.MustParse(uri.ID), corecontext.MustGetAuthenticated(c).ID)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(approveRequestResponse{RedirectURL: redirectURL}))
}
