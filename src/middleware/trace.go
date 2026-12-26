package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/cst"
)

func (m *Middleware) Trace(c *gin.Context) {
	traceId := uuid.Must(uuid.NewV7()).String()
	c.Set(cst.MiddlewareKeyTraceId, traceId)
	c.Header("X-Trace-Id", traceId)
	c.Next()
}
