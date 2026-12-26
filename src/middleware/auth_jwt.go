package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/core/cst"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/util/binder"
	jwtutil "github.com/zakiverse/zakiverse-api/util/jwt"
	"github.com/zakiverse/zakiverse-api/util/response"
)

type authJWTHeader struct {
	Authorization string `header:"Authorization" validate:"required,startswith=Bearer "`
}

// @ErrorCode
var _ = []code.Code{
	code.AuthInvalidToken,
}

// AuthJWT resolves the bearer token to its account. The account is read on every
// request, so a role change takes effect at once instead of when the token expires.
// @Security BearerAuth
func (m *Middleware) AuthJWT(c *gin.Context) {
	var header authJWTHeader
	if !binder.ShouldBindHeader(c, &header) {
		c.Abort()
		return
	}

	claims, err := jwtutil.Parse(strings.TrimPrefix(header.Authorization, "Bearer "), m.credential.JwtSecret)
	if err != nil {
		response.Error(c, code.AuthInvalidToken, response.NewError().WithDebug(err))
		c.Abort()
		return
	}

	account, codeErr := m.service.Account.FindOneById(c.Request.Context(), claims.AccountId)
	if codeErr.Code() == code.ModelNotFound {
		response.Error(c, code.AuthInvalidToken, nil)
		c.Abort()
		return
	}
	if !codeErr.OK() {
		response.Error(c, codeErr.Code(), response.NewError().WithDebug(codeErr.Error()))
		c.Abort()
		return
	}

	m.setAccountKeys(c, account)
	c.Next()
}

func (m *Middleware) setAccountKeys(c *gin.Context, account modelx.Account) {
	c.Set(cst.MiddlewareKeyAccountId, account.ID.String())
	c.Set(cst.MiddlewareKeyAccountRole, account.Role)
	c.Set(cst.MiddlewareKeyAccountUsername, account.Username)
}
