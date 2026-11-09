package routes

import (
	"backend/cms/controllers"
	"backend/cms/repositories"
	"backend/cms/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CompanyRoutes(r *gin.RouterGroup, db *gorm.DB) {
	companyRepo := repositories.NewCompanyRepository(db)
	companyService := services.NewCompanyService(companyRepo)
	companyController := controllers.NewCompanyController(companyService)

	companies := r.Group("/companies")

	companies.GET("/", companyController.GetCompanies)
	companies.GET("/:id", companyController.GetCompany)
	companies.POST("/", companyController.PostCompany)
	companies.PUT("/:id", companyController.UpdateCompany)
	companies.DELETE("/:id", companyController.DeleteCompany)
}
