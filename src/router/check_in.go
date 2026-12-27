package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	clientcheckin "github.com/zakiverse/zakiverse-api/src/handler/client/check_in"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type CheckInDependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Middleware *middleware.Middleware
	Service    *service.Service
}

func CheckIn(router *gin.RouterGroup, d CheckInDependency) {
	clientHandler := clientcheckin.New(clientcheckin.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	auth := router.Group("check-in", d.Middleware.AuthFirebase)
	{
		auth.GET("", clientHandler.FindAll)
		auth.POST(":id", clientHandler.Claim)
	}
}
