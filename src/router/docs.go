package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/docs"
	"github.com/zakiverse/zakiverse-api/src/middleware"
)

const scalarHTML = `<!doctype html>
<html>
<head><title>API Reference</title><meta charset="utf-8"></head>
<body>
  <script id="api-reference" data-url="/docs/openapi.json"></script>
  <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
</body>
</html>`

func Docs(r gin.IRouter, m *middleware.Middleware) {
	docsGroup := r.Group("docs", m.AuthFirebase, m.EnforcePermission)
	docsGroup.GET("", func(c *gin.Context) {
		c.Data(200, "text/html; charset=utf-8", []byte(scalarHTML))
	})
	docsGroup.GET("openapi.json", func(c *gin.Context) {
		c.Data(200, "application/json", docs.OpenAPISpec)
	})
}
