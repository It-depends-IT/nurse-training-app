package routes

import (
	"backend/cms/controllers"
	"backend/cms/repositories"
	"backend/cms/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func UserCaseProgressRoutes(r *gin.RouterGroup, db *gorm.DB) {
	repo := repositories.NewUserCaseProgressRepository(db)
	svc := services.NewUserCaseProgressService(repo)
	ctrl := controllers.NewUserCaseProgressController(svc)

	progress := r.Group("/user-case-progress")

	progress.GET("/", ctrl.GetUserCaseProgress)
	progress.GET("/:user_id/:case_id", ctrl.GetUserCaseProgressByID)
	progress.POST("/", ctrl.PostUserCaseProgress)
	progress.PUT("/:user_id/:case_id", ctrl.UpdateUserCaseProgress)
	progress.DELETE("/:user_id/:case_id", ctrl.DeleteUserCaseProgress)
}
