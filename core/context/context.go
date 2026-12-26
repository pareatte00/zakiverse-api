package context

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/cst"
)

type AuthenticatedAccount struct {
	ID       uuid.UUID
	Role     string
	Username string
}

func MustGetAuthenticated(c *gin.Context) AuthenticatedAccount {
	return AuthenticatedAccount{
		ID:       uuid.MustParse(c.GetString(cst.MiddlewareKeyAccountId)),
		Role:     c.GetString(cst.MiddlewareKeyAccountRole),
		Username: c.GetString(cst.MiddlewareKeyAccountUsername),
	}
}

func GetTraceId(c *gin.Context) string {
	return c.GetString(cst.MiddlewareKeyTraceId)
}

// MustGetBypassOwnerScope returns the grant's bypass_owner_scope flag set by
// EnforcePermission. True when the actor's role can act on any resource for
// this route; false when the actor is restricted to resources they own.
// Returns false (the safe default) if the middleware did not run.
func MustGetBypassOwnerScope(c *gin.Context) bool {
	return c.GetBool(cst.MiddlewareKeyBypassOwnerScope)
}
