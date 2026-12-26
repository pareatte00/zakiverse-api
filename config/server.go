package config

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/logger"
)

func ServerConfig(router *gin.Engine, port string) *http.Server {
	router.MaxMultipartMemory = 5 << 20

	// WriteTimeout is a hard ceiling on a handler's total run time: past it the
	// socket is closed under the handler, which still logs its status, so the
	// access log says 200 while the client got a reset. The header timeout is
	// what keeps slow-loris out.
	s := &http.Server{
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	if port == "" {
		log.Fatal("Failed to run server because port config is undefined")
	} else {
		s.Addr = ":" + port
		logger.Info("Server Running", logger.Field("port", port))
	}

	return s
}
