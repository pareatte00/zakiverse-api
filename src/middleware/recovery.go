package middleware

import (
	"errors"
	"fmt"
	"net"
	"os"
	"runtime/debug"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/core/cst"
	"github.com/zakiverse/zakiverse-api/logger"
	"github.com/zakiverse/zakiverse-api/util/response"
	"go.uber.org/zap"
)

// @ErrorCode
var _ = []code.Code{
	code.HttpInternalServerError,
}

// Recovery turns a panic below it into an ordinary 500.
//
// Registered INSIDE Trace rather than on the engine where gin's own sits, for
// two reasons. trace_id and the route template exist by then, so the line can
// name what died. And catching the panic BELOW RequestLog lets that middleware
// finish: it logs after c.Next() with no defer, so a panic unwinding past it
// drops the access-log line and the request disappears from every log we keep.
//
// gin.Recovery() stays on the engine as the outer backstop, for anything that
// panics above this point.
func (m *Middleware) Recovery(c *gin.Context) {
	defer func() {
		rec := recover()
		if rec == nil {
			return
		}

		// A client that hung up mid-write is not a server fault, and the
		// response below could not be delivered anyway. Abort quietly so a
		// flaky network does not read as a 500 spike.
		if isBrokenPipe(rec) {
			logger.Warning("client disconnected",
				logger.Field(cst.LoggerKeyMethod, c.Request.Method),
				logger.Field(cst.LoggerKeyPath, response.RequestPath(c)),
				logger.Field(cst.LoggerKeyTraceId, c.GetString(cst.MiddlewareKeyTraceId)),
			)
			c.Abort()
			return
		}

		fields := []zap.Field{
			logger.Field(cst.LoggerKeyCode, code.HttpInternalServerError),
			logger.Field(cst.LoggerKeyMethod, c.Request.Method),
			logger.Field(cst.LoggerKeyPath, response.RequestPath(c)),
			logger.Field(cst.LoggerKeyTraceId, c.GetString(cst.MiddlewareKeyTraceId)),
			logger.Field(cst.LoggerKeyPanic, fmt.Sprint(rec)),
			logger.Field(cst.LoggerKeyPanicStack, string(debug.Stack())),
		}
		if accountId := c.GetString(cst.MiddlewareKeyAccountId); accountId != "" {
			fields = append(fields, logger.Field(cst.LoggerKeyAccountId, accountId))
		}
		logger.ErrorNoStack("panic recovered", fields...)

		// Silent because the line above already carries everything the response
		// logger would emit, plus the stack. WithDebug still fills the dev-mode
		// response body, which Silent does not touch.
		response.Error(c, code.HttpInternalServerError, response.NewError().
			WithDebug(fmt.Errorf("panic: %v", rec)).
			Silent())
		c.Abort()
	}()

	c.Next()
}

// isBrokenPipe reports a panic that is really the client having gone away
// mid-write, which surfaces as a write syscall error rather than a bug.
func isBrokenPipe(rec any) bool {
	err, ok := rec.(error)
	if !ok {
		return false
	}
	var opErr *net.OpError
	if !errors.As(err, &opErr) {
		return false
	}
	var sysErr *os.SyscallError
	if !errors.As(opErr, &sysErr) {
		return false
	}
	msg := strings.ToLower(sysErr.Error())
	return strings.Contains(msg, "broken pipe") ||
		strings.Contains(msg, "connection reset by peer")
}
