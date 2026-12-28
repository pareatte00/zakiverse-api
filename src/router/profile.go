package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	clientprofile "github.com/zakiverse/zakiverse-api/src/handler/client/profile"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type ProfileDependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Middleware *middleware.Middleware
	Service    *service.Service
}

func Profile(router *gin.RouterGroup, d ProfileDependency) {
	clientHandler := clientprofile.New(clientprofile.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	auth := router.Group("profile", d.Middleware.AuthFirebase)
	{
		auth.GET("me", clientHandler.Me)
		auth.PUT("me", clientHandler.UpdateMe)
		auth.GET(":identifier", clientHandler.FindOne)
		auth.GET(":identifier/challenge", clientHandler.FindChallenges)
		auth.GET(":identifier/collection", clientHandler.FindCollection)
	}
}
