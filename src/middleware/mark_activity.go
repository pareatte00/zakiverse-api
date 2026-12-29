package middleware

import "github.com/gin-gonic/gin"

// MarkActivity notes that a request may have changed something. It does so
// afterwards, so whoever looks finds the change.
func (m *Middleware) MarkActivity(c *gin.Context) {
	defer m.activity.Mark()
	c.Next()
}
