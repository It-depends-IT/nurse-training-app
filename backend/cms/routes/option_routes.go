package routes

import (
	"backend/cms/controllers"
	"backend/cms/repositories"
	"backend/cms/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func OptionRoutes(r *gin.RouterGroup, db *gorm.DB) {
	optionRepo := repositories.NewOptionRepository(db)
	optionService := services.NewOptionService(optionRepo)
	optionController := controllers.NewOptionController(optionService)

	options := r.Group("/options")

	options.GET("/", optionController.GetOptions)
	options.GET("/:id", optionController.GetOption)
	options.POST("/", optionController.PostOption)
	options.PUT("/:id", optionController.UpdateOption)
	options.DELETE("/:id", optionController.DeleteOption)
}
