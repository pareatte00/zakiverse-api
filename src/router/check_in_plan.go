package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	admincheckinplan "github.com/zakiverse/zakiverse-api/src/handler/admin/check_in_plan"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type CheckInPlanDependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Middleware *middleware.Middleware
	Service    *service.Service
}

func CheckInPlan(router *gin.RouterGroup, d CheckInPlanDependency) {
	adminHandler := admincheckinplan.New(admincheckinplan.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	admin := router.Group("admin/check-in-plan", d.Middleware.AuthFirebase, d.Middleware.EnforcePermission, d.Middleware.RecordChange)
	{
		admin.POST("", adminHandler.CreateOne)
		admin.GET("", adminHandler.FindAll)
		admin.GET(":id", adminHandler.FindOneById)
		admin.PUT(":id", adminHandler.UpdateOne)
		admin.DELETE(":id", adminHandler.DeleteOne)
	}
}
