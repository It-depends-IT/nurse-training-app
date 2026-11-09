package controllers

import (
	"backend/cms/services"
	"backend/shared/models"
	"net/http"

	"github.com/gin-gonic/gin"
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
	cases, err := ctrl.Service.GetCases()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve cases",
		})
		return
	}

	c.JSON(http.StatusOK, cases)
}

func (ctrl *CaseController) GetCase(c *gin.Context) {
	caseModel, err := ctrl.Service.GetCase(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve case",
		})
		return
	}

	c.JSON(http.StatusOK, caseModel)
}

func (ctrl *CaseController) PostCase(c *gin.Context) {
	var caseModel models.Case

	if err := c.ShouldBindJSON(&caseModel); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to create case",
		})
		return
	}

	if err := ctrl.Service.CreateCase(&caseModel); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}

	c.JSON(http.StatusOK, caseModel)
}

func (ctrl *CaseController) UpdateCase(c *gin.Context) {
	var caseModel models.Case

	if err := c.ShouldBindJSON(&caseModel); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{})
		return
	}

	if err := ctrl.Service.UpdateCase(&caseModel); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update case",
		})
		return
	}

	c.JSON(http.StatusOK, caseModel)
}

func (ctrl *CaseController) DeleteCase(c *gin.Context) {
	err := ctrl.Service.DeleteCase(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete case",
		})
		return
	}

	c.JSON(http.StatusOK, "case deleted")
}
