package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/code"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/core/cst"
	"github.com/zakiverse/zakiverse-api/core/permission"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.HttpForbidden,
}

// EnforcePermission gates requests on the resolver. Must run after
// AuthFirebase. Stores the grant's bypass_owner_scope flag in gin context so
// service-layer ownership checks can read it.
func (m *Middleware) EnforcePermission(c *gin.Context) {
	auth := corecontext.MustGetAuthenticated(c)
	key := permission.Key(c.Request.Method + ":" + c.FullPath())

	grant, err := m.permission.Grant(c.Request.Context(), auth.Role, key)
	if err != nil {
		response.Error(c, code.HttpInternalServerError, response.NewError().WithDebug(err))
		c.Abort()
		return
	}
	if !grant.Granted {
		response.Error(c, code.HttpForbidden, nil)
		c.Abort()
		return
	}
	c.Set(cst.MiddlewareKeyBypassOwnerScope, grant.BypassOwnerScope)
	c.Next()
}
