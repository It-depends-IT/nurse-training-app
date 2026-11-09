package controllers

import (
		"backend/cms/services"
		"backend/shared/models"
		"net/http"

		"github.com/gin-gonic/gin"
)

type UserCaseProgressController struct {
	Service *services.UserCaseProgressService
}

func NewUserCaseProgressController(service *services.UserCaseProgressService) *UserCaseProgressController {
	return &UserCaseProgressController{
		Service: service,
	}
}

func (ctrl *UserCaseProgressController) GetUserCaseProgress(c *gin.Context) {
	progresses, err := ctrl.Service.GetUserCaseProgress()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve user case progress",
		})
		return
	}

	c.JSON(http.StatusOK, progresses)
}

func (ctrl *UserCaseProgressController) GetUserCaseProgressByID(c *gin.Context) {
	userID := c.Param("userId")
	caseID := c.Param("caseId")

	progress, err := ctrl.Service.GetUserCaseProgressByID(userID, caseID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve user case progress",
		})
		return
	}

	c.JSON(http.StatusOK, progress)
}

func (ctrl *UserCaseProgressController) PostUserCaseProgress(c *gin.Context) {
	var progress models.UserCaseProgress

	if err := c.ShouldBindJSON(&progress); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to bind JSON for user case progress",
		})
		return
	}

	if err := ctrl.Service.CreateUserCaseProgress(&progress); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}

	c.JSON(http.StatusOK, progress)
}

func (ctrl *UserCaseProgressController) UpdateUserCaseProgress(c *gin.Context) {
	var progress models.UserCaseProgress

	if err := c.ShouldBindJSON(&progress); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{})
		return
	}

	if err := ctrl.Service.UpdateUserCaseProgress(&progress); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update user case progress",
		})
		return
	}

	c.JSON(http.StatusOK, progress)
}

func (ctrl *UserCaseProgressController) DeleteUserCaseProgress(c *gin.Context) {
	userID := c.Param("userId")
	caseID := c.Param("caseId")

	err := ctrl.Service.DeleteUserCaseProgress(userID, caseID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete user case progress",
		})
		return
	}

	c.JSON(http.StatusOK, "user case progress deleted")
}
