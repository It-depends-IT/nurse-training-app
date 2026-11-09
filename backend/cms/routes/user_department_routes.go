package routes

import (
	"backend/cms/controllers"
	"backend/cms/repositories"
	"backend/cms/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func UserDepartmentRoutes(r *gin.RouterGroup, db *gorm.DB) {
	repo := repositories.NewUserDepartmentRepository(db)
	svc := services.NewUserDepartmentService(repo)
	ctrl := controllers.NewUserDepartmentController(svc)

	departments := r.Group("/user-departments")

	departments.GET("/", ctrl.GetUserDepartments)
	departments.GET("/:user_id/:department_id", ctrl.GetUserDepartmentByID)
	departments.POST("/", ctrl.PostUserDepartment)
	departments.PUT("/:user_id/:department_id", ctrl.UpdateUserDepartment)
	departments.DELETE("/:user_id/:department_id", ctrl.DeleteUserDepartment)
}
