package controllers

import (
	"backend/cms/services"
	"backend/shared/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type QuestionController struct {
	Service *services.QuestionService
}

func NewQuestionController(service *services.QuestionService) *QuestionController {
	return &QuestionController{
		Service: service,
	}
}

func (ctrl *QuestionController) GetQuestions(c *gin.Context) {
	questions, err := ctrl.Service.GetQuestions()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve questions",
		})
		return
	}

	c.JSON(http.StatusOK, questions)
}

func (ctrl *QuestionController) GetQuestion(c *gin.Context) {
	question, err := ctrl.Service.GetQuestion(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve question",
		})
		return
	}

	c.JSON(http.StatusOK, question)
}

func (ctrl *QuestionController) PostQuestion(c *gin.Context) {
	var question models.Question

	if err := c.ShouldBindJSON(&question); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to create question",
		})
		return
	}

	if err := ctrl.Service.CreateQuestion(&question); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}

	c.JSON(http.StatusOK, question)
}

func (ctrl *QuestionController) UpdateQuestion(c *gin.Context) {
	var question models.Question

	if err := c.ShouldBindJSON(&question); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{})
		return
	}

	if err := ctrl.Service.UpdateQuestion(&question); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update question",
		})
		return
	}

	c.JSON(http.StatusOK, question)
}

func (ctrl *QuestionController) DeleteQuestion(c *gin.Context) {
	err := ctrl.Service.DeleteQuestion(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete question",
		})
		return
	}

	c.JSON(http.StatusOK, "question deleted")
}
