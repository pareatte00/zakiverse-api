package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/src/service"
	"github.com/zakiverse/zakiverse-api/util/response"
)

func empty(c *gin.Context) {
	response.Http(c, http.StatusNotFound, nil)
}

// health is the liveness probe — always 200 if the process is up. It must NOT
// check dependencies: a DB blip here would make the platform restart the app,
// which can't fix an outage. Deep checks live in /health/ready.
func health(c *gin.Context) {
	response.Http(c, http.StatusOK, nil)
}

// ready is the readiness probe — verifies the DB. Returns 503 when not ready so
// an orchestrator can route around the instance. Detail-free (unauthenticated
// endpoint).
func ready(svc *service.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		r := svc.Monitoring.Readiness(c.Request.Context())
		status := http.StatusOK
		if !r.Ready {
			status = http.StatusServiceUnavailable
		}
		response.Http(c, status, response.NewHttp().WithPayload(r))
	}
}
