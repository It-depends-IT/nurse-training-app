package routes

import (
	"backend/cms/controllers"
	"backend/cms/repositories"
	"backend/cms/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func TermRoutes(r *gin.RouterGroup, db *gorm.DB) {
	termRepo := repositories.NewTermRepository(db)
	termService := services.NewTermService(termRepo)
	termController := controllers.NewTermController(termService)

	terms := r.Group("/terms")

	terms.GET("/", termController.GetTerms)
	terms.GET("/:id", termController.GetTerm)
	terms.POST("/", termController.PostTerm)
	terms.PUT("/:id", termController.UpdateTerm)
	terms.DELETE("/:id", termController.DeleteTerm)
}
