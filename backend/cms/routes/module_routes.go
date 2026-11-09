package routes

import (
	"backend/cms/controllers"
	"backend/cms/repositories"
	"backend/cms/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func ModuleRoutes(r *gin.RouterGroup, db *gorm.DB) {
	moduleRepo := repositories.NewModuleRepository(db)
	moduleService := services.NewModuleService(moduleRepo)
	moduleController := controllers.NewModuleController(moduleService)

	modules := r.Group("/modules")

	modules.GET("/", moduleController.GetModules)
	modules.GET("/:id", moduleController.GetModule)
	modules.POST("/", moduleController.PostModule)
	modules.PUT("/:id", moduleController.UpdateModule)
	modules.DELETE("/:id", moduleController.DeleteModule)
}
