package mcp

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/util/response"
)

type connectionResponse struct {
	ID         uuid.UUID  `json:"id"`
	ClientName string     `json:"client_name"`
	CreatedAt  time.Time  `json:"created_at"`
	ApprovedAt *time.Time `json:"approved_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	// The connection lapses here unless the AI client keeps using it.
	ExpiresAt *time.Time `json:"expires_at"`
}

// @Response 200 list
type findConnectionsResponse []connectionResponse

// @Summary List my AI connections
// @Description The AI clients connected to the admin MCP server as the signed-in admin.
// @Tag Admin / MCP
func (h Handler) FindConnections(c *gin.Context) {
	rows, codeErr := h.service.McpOAuth.FindConnections(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	out := make(findConnectionsResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, connectionResponse{
			ID:         row.ID,
			ClientName: row.ClientName,
			CreatedAt:  row.CreatedAt,
			ApprovedAt: row.ApprovedAt,
			LastUsedAt: row.LastUsedAt,
			ExpiresAt:  row.RefreshExpiresAt,
		})
	}
	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(out))
}
