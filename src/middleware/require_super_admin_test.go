package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/cst"
	"github.com/zakiverse/zakiverse-api/core/permission"
)

type superTestResolver struct{}

func (superTestResolver) IsSuper(role string) bool { return role == "super_admin" }
func (superTestResolver) Grant(context.Context, string, permission.Key) (permission.Grant, error) {
	return permission.Grant{Granted: true}, nil
}
func (superTestResolver) EffectiveFor(context.Context, string) (map[permission.Key]permission.Grant, error) {
	return nil, nil
}
func (superTestResolver) Invalidate() {}
func TestRequireSuperAdminRejectsOrdinaryRoleWithGrants(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, role := range []string{"admin", "super_admin"} {
		t.Run(role, func(t *testing.T) {
			m := &Middleware{permission: superTestResolver{}}
			r := gin.New()
			r.Use(func(c *gin.Context) {
				c.Set(cst.MiddlewareKeyAccountId, "11111111-1111-4111-8111-111111111111")
				c.Set(cst.MiddlewareKeyAccountRole, role)
			})
			r.GET("/", m.RequireSuperAdmin, m.EnforcePermission, func(c *gin.Context) { c.Status(204) })
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
			want := 403
			if role == "super_admin" {
				want = 204
			}
			if w.Code != want {
				t.Fatalf("got %d, want %d", w.Code, want)
			}
		})
	}
}
