package controllers

import (
	"backend/courses/services"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CaseController struct {
	Service *services.CaseService
}

func NewCaseController(service *services.CaseService) *CaseController {
	return &CaseController{
		Service: service,
	}
}

func (ctrl *CaseController) GetCases(c *gin.Context) {
	moduleId, err := uuid.Parse(c.Param("moduleId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid module id",
		})
		return
	}

	cases, err := ctrl.Service.GetCases(moduleId)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve cases",
		})
		return
	}

	c.JSON(http.StatusOK, cases)
}

func (ctrl *CaseController) GetCase(c *gin.Context) {
	moduleId, err := uuid.Parse(c.Param("moduleId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid module id",
		})
		return
	}

	caseId, err := uuid.Parse(c.Param("caseId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid case id",
		})
		return
	}

	foundCase, err := ctrl.Service.GetCase(moduleId, caseId)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Case not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve case",
		})
		return
	}

	c.JSON(http.StatusOK, foundCase)
}
