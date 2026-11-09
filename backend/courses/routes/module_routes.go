package routes

import (
	"backend/courses/controllers"
	"backend/courses/repositories"
	"backend/courses/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func ModuleRoutes(r *gin.Engine, db *gorm.DB) {
	moduleRepo := repositories.NewModuleRepository(db)

	moduleService := services.NewModuleService(moduleRepo)

	moduleController := controllers.NewModuleController(moduleService)

	modules := r.Group("/modules")

	modules.GET("/", moduleController.GetModules)

	modules.GET("/:moduleId", moduleController.GetModule)
}
