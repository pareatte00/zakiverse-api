package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	"github.com/zakiverse/zakiverse-api/core/cst"
	"github.com/zakiverse/zakiverse-api/logger"
	adminmcp "github.com/zakiverse/zakiverse-api/src/handler/admin/mcp"
	mcpserver "github.com/zakiverse/zakiverse-api/src/handler/mcp_server"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type McpDependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Middleware *middleware.Middleware
	Service    *service.Service
}

// Mcp is the dashboard side of connecting an AI client: the admin reviews
// and approves the request, and can list or disconnect their connections.
func Mcp(router *gin.RouterGroup, d McpDependency) {
	handler := adminmcp.New(adminmcp.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	admin := router.Group("admin/mcp", d.Middleware.AuthFirebase, d.Middleware.EnforcePermission)
	{
		admin.GET("requests/:id", handler.FindRequest)
		admin.POST("requests/:id/approve", handler.ApproveRequest)
		admin.GET("connections", handler.FindConnections)
		admin.DELETE("connections/:id", handler.DeleteConnection)
	}
}

// McpServer mounts the admin MCP server and its OAuth endpoints at the
// domain root, where MCP clients look for them. Off unless BACKOFFICE_URL is set.
func McpServer(engine *gin.Engine, s *service.Service) {
	if !s.McpOAuth.Enabled() {
		return
	}
	h, err := mcpserver.New(s.McpOAuth, engine)
	if err != nil {
		logger.Error("Admin MCP server disabled", logger.Field(cst.LoggerKeyError, err))
		return
	}
	mcp := gin.WrapF(h.MCP)
	engine.POST(mcpserver.PathMCP, mcp)
	engine.GET(mcpserver.PathMCP, mcp)
	engine.DELETE(mcpserver.PathMCP, mcp)
	engine.POST(mcpserver.PathRegister, gin.WrapF(h.Register))
	engine.GET(mcpserver.PathAuthorize, gin.WrapF(h.Authorize))
	engine.POST(mcpserver.PathToken, gin.WrapF(h.Token))
	engine.GET(mcpserver.PathResourceMetadata, gin.WrapF(h.ResourceMetadata))
	engine.GET(mcpserver.PathResourceMetadata+mcpserver.PathMCP, gin.WrapF(h.ResourceMetadata))
	engine.GET(mcpserver.PathAuthServerMetadata, gin.WrapF(h.AuthServerMetadata))
}
