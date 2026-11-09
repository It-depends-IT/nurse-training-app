package routes

import (
	"backend/cms/controllers"
	"backend/cms/repositories"
	"backend/cms/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func TheoryRoutes(r *gin.RouterGroup, db *gorm.DB) {
	theoryRepo := repositories.NewTheoryRepository(db)
	theoryService := services.NewTheoryService(theoryRepo)
	theoryController := controllers.NewTheoryController(theoryService)

	theories := r.Group("/theories")

	theories.GET("/", theoryController.GetTheories)
	theories.GET("/:id", theoryController.GetTheory)
	theories.POST("/", theoryController.PostTheory)
	theories.PUT("/:id", theoryController.UpdateTheory)
	theories.DELETE("/:id", theoryController.DeleteTheory)
}
