package mcp

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.McpRequestNotFound,
}

// @Uri
type findRequestUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Response 200
type findRequestResponse struct {
	ID uuid.UUID `json:"id"`
	// Name the AI client registered with. Self-declared; redirect_uri is what is checked.
	ClientName string `json:"client_name"`
	// Where the code goes after approval: one of the allowlisted AI-client callbacks.
	RedirectURI string    `json:"redirect_uri"`
	ExpiresAt   time.Time `json:"expires_at"`
	// Send the browser here to decline.
	DenyURL string `json:"deny_url"`
}

// @Summary Get a pending AI connection request
// @Description What the dashboard shows before an admin connects an AI client (Claude) to the admin MCP server as themselves.
// @Tag Admin / MCP
func (h Handler) FindRequest(c *gin.Context) {
	var uri findRequestUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	req, codeErr := h.service.McpOAuth.FindRequest(c.Request.Context(), uuid.MustParse(uri.ID))
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(findRequestResponse{
		ID:          req.ID,
		ClientName:  req.ClientName,
		RedirectURI: req.RedirectURI,
		ExpiresAt:   req.ExpiresAt,
		DenyURL:     req.DenyURL,
	}))
}
