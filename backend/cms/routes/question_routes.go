package routes

import (
	"backend/cms/controllers"
	"backend/cms/repositories"
	"backend/cms/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func QuestionRoutes(r *gin.RouterGroup, db *gorm.DB) {
	questionRepo := repositories.NewQuestionRepository(db)
	questionService := services.NewQuestionService(questionRepo)
	questionController := controllers.NewQuestionController(questionService)

	questions := r.Group("/questions")

	questions.GET("/", questionController.GetQuestions)
	questions.GET("/:id", questionController.GetQuestion)
	questions.POST("/", questionController.PostQuestion)
	questions.PUT("/:id", questionController.UpdateQuestion)
	questions.DELETE("/:id", questionController.DeleteQuestion)
}
