package routes

import (
	"backend/cms/controllers"
	"backend/cms/repositories"
	"backend/cms/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CaseRoutes(r *gin.RouterGroup, db *gorm.DB) {
	caseRepo := repositories.NewCaseRepository(db)
	caseService := services.NewCaseService(caseRepo)
	caseController := controllers.NewCaseController(caseService)

	cases := r.Group("/cases")

	cases.GET("/", caseController.GetCases)
	cases.GET("/:id", caseController.GetCase)
	cases.POST("/", caseController.PostCase)
	cases.PUT("/:id", caseController.UpdateCase)
	cases.DELETE("/:id", caseController.DeleteCase)
}
