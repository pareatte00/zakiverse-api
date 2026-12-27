package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/code"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// RequireSuperAdmin gates a route to super-admin roles only via the cached
// permission resolver (no per-request DB lookup). Must run after AuthFirebase.
// For routes that should not be registered in the permission registry.
func (m *Middleware) RequireSuperAdmin(c *gin.Context) {
	auth := corecontext.MustGetAuthenticated(c)
	if !m.permission.IsSuper(auth.Role) {
		response.Error(c, code.HttpForbidden, nil)
		c.Abort()
		return
	}
	c.Next()
}
