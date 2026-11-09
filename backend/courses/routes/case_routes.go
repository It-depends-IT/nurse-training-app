package routes

import (
	"backend/courses/controllers"
	"backend/courses/repositories"
	"backend/courses/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CaseRoutes(r *gin.Engine, db *gorm.DB) {
	caseRepo := repositories.NewCaseRepository(db)

	caseService := services.NewCaseService(caseRepo)

	caseController := controllers.NewCaseController(caseService)

	cases := r.Group("/modules/:moduleId/cases")

	cases.GET("/", caseController.GetCases)

	cases.GET("/:caseId", caseController.GetCase)
}
