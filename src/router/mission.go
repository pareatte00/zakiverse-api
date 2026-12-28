package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	clientmission "github.com/zakiverse/zakiverse-api/src/handler/client/mission"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type MissionDependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Middleware *middleware.Middleware
	Service    *service.Service
}

func Mission(router *gin.RouterGroup, d MissionDependency) {
	clientHandler := clientmission.New(clientmission.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	auth := router.Group("mission", d.Middleware.AuthFirebase)
	{
		auth.GET("", clientHandler.FindAll)
		auth.POST(":code/claim", clientHandler.Claim)
	}
}
