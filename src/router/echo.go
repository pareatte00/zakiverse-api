package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	clientecho "github.com/zakiverse/zakiverse-api/src/handler/client/echo"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type EchoDependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Middleware *middleware.Middleware
	Service    *service.Service
}

func Echo(router *gin.RouterGroup, d EchoDependency) {
	clientHandler := clientecho.New(clientecho.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	auth := router.Group("echo", d.Middleware.AuthFirebase)
	{
		auth.GET("", clientHandler.FindAll)
		auth.GET("big-pull", clientHandler.FindBigPulls)
		auth.POST(":id/pick", clientHandler.Pick)
	}
}
