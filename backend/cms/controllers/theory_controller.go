package controllers

import (
	"backend/cms/services"
	"backend/shared/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TheoryController struct {
	Service *services.TheoryService
}

func NewTheoryController(service *services.TheoryService) *TheoryController {
	return &TheoryController{
		Service: service,
	}
}

func (ctrl *TheoryController) GetTheories(c *gin.Context) {
	theories, err := ctrl.Service.GetTheories()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve theories",
		})
		return
	}

	c.JSON(http.StatusOK, theories)
}

func (ctrl *TheoryController) GetTheory(c *gin.Context) {
	theory, err := ctrl.Service.GetTheory(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve theory",
		})
		return
	}

	c.JSON(http.StatusOK, theory)
}

func (ctrl *TheoryController) PostTheory(c *gin.Context) {
	var theory models.Theory

	if err := c.ShouldBindJSON(&theory); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to create theory",
		})
		return
	}

	if err := ctrl.Service.CreateTheory(&theory); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}

	c.JSON(http.StatusOK, theory)
}

func (ctrl *TheoryController) UpdateTheory(c *gin.Context) {
	var theory models.Theory

	if err := c.ShouldBindJSON(&theory); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{})
		return
	}

	if err := ctrl.Service.UpdateTheory(&theory); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update theory",
		})
		return
	}

	c.JSON(http.StatusOK, theory)
}

func (ctrl *TheoryController) DeleteTheory(c *gin.Context) {
	err := ctrl.Service.DeleteTheory(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete theory",
		})
		return
	}

	c.JSON(http.StatusOK, "theory deleted")
}
