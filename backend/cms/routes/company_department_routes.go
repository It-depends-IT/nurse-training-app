package routes

import (
	"backend/cms/controllers"
	"backend/cms/repositories"
	"backend/cms/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CompanyDepartmentRoutes(r *gin.RouterGroup, db *gorm.DB) {
	companyDepartmentRepo := repositories.NewCompanyDepartmentRepository(db)
	companyDepartmentService := services.NewCompanyDepartmentService(companyDepartmentRepo)
	companyDepartmentController := controllers.NewCompanyDepartmentController(companyDepartmentService)

	departments := r.Group("/company-departments")

	departments.GET("/", companyDepartmentController.GetCompanyDepartments)
	departments.GET("/:id", companyDepartmentController.GetCompanyDepartment)
	departments.POST("/", companyDepartmentController.PostCompanyDepartment)
	departments.PUT("/:id", companyDepartmentController.UpdateCompanyDepartment)
	departments.DELETE("/:id", companyDepartmentController.DeleteCompanyDepartment)
}
