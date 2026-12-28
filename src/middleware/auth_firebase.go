package middleware

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/core/cst"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/util/binder"
	jwtutil "github.com/zakiverse/zakiverse-api/util/jwt"
	"github.com/zakiverse/zakiverse-api/util/response"
)

const (
	firebaseIDTokenIssuer = "https://securetoken.google.com/"
	firebaseSessionIssuer = "https://session.firebase.google.com/"
)

type authFirebaseHeader struct {
	Authorization string `header:"Authorization" validate:"required,startswith=Bearer "`
}

// @ErrorCode
var _ = []code.Code{
	code.AuthInvalidToken,
}

// AuthFirebase resolves the bearer token to its account. The account is read on
// every request, so a role change takes effect at once instead of when the token expires.
// @Security BearerAuth
func (m *Middleware) AuthFirebase(c *gin.Context) {
	var header authFirebaseHeader
	if !binder.ShouldBindHeader(c, &header) {
		c.Abort()
		return
	}

	account, codeErr := m.accountOfToken(c.Request.Context(), strings.TrimPrefix(header.Authorization, "Bearer "))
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

	// Also here, so taking somebody off the whitelist ends their open session.
	if !m.config.Auth.IsEmailAllowed(account.Email) {
		response.Error(c, code.AuthInvalidToken, nil)
		c.Abort()
		return
	}

	m.setAccountKeys(c, account)
	c.Next()
}

// accountOfToken accepts a Firebase ID token, a Firebase session cookie (what the
// website holds), or the short-lived token the admin MCP server mints for its own
// calls. The issuer only picks the verifier; each verifier checks it again.
func (m *Middleware) accountOfToken(ctx context.Context, token string) (modelx.Account, code.I) {
	var claims jwt.RegisteredClaims
	if _, _, err := jwt.NewParser().ParseUnverified(token, &claims); err != nil {
		return modelx.Account{}, code.AuthInvalidToken.Err().WithError(err)
	}

	verify := m.outbound.Firebase.Auth.VerifyIDToken
	switch {
	case claims.Issuer == jwtutil.Issuer:
		own, err := jwtutil.Parse(token, m.credential.JwtSecret)
		if err != nil {
			return modelx.Account{}, code.AuthInvalidToken.Err().WithError(err)
		}
		return m.service.Account.FindOneById(ctx, own.AccountId)
	case strings.HasPrefix(claims.Issuer, firebaseSessionIssuer):
		verify = m.outbound.Firebase.Auth.VerifySessionCookie
	case !strings.HasPrefix(claims.Issuer, firebaseIDTokenIssuer):
		return modelx.Account{}, code.AuthInvalidToken.Err()
	}

	verified, err := verify(ctx, token)
	if err != nil {
		return modelx.Account{}, code.AuthInvalidToken.Err().WithError(err)
	}
	return m.service.Account.FindOneByFirebaseUID(ctx, verified.UID)
}

func (m *Middleware) setAccountKeys(c *gin.Context, account modelx.Account) {
	c.Set(cst.MiddlewareKeyAccountId, account.ID.String())
	c.Set(cst.MiddlewareKeyAccountRole, account.Role)
	c.Set(cst.MiddlewareKeyAccountUsername, account.Username)
}
