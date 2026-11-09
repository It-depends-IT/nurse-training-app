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
	progress.GET("/:userId/:caseId", ctrl.GetUserCaseProgressByID)
	progress.POST("/", ctrl.PostUserCaseProgress)
	progress.PUT("/:userId/:caseId", ctrl.UpdateUserCaseProgress)
	progress.DELETE("/:userId/:caseId", ctrl.DeleteUserCaseProgress)
}
