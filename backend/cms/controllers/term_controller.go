package controllers

import (
	"backend/cms/services"
	"backend/shared/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TermController struct {
	Service *services.TermService
}

func NewTermController(service *services.TermService) *TermController {
	return &TermController{
		Service: service,
	}
}

func (ctrl *TermController) GetTerms(c *gin.Context) {
	terms, err := ctrl.Service.GetTerms()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve terms",
		})
		return
	}

	c.JSON(http.StatusOK, terms)
}

func (ctrl *TermController) GetTerm(c *gin.Context) {
	term, err := ctrl.Service.GetTerm(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve term",
		})
		return
	}

	c.JSON(http.StatusOK, term)
}

func (ctrl *TermController) PostTerm(c *gin.Context) {
	var term models.Term

	if err := c.ShouldBindJSON(&term); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to create term",
		})
		return
	}

	if err := ctrl.Service.CreateTerm(&term); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}

	c.JSON(http.StatusOK, term)
}

func (ctrl *TermController) UpdateTerm(c *gin.Context) {
	var term models.Term

	if err := c.ShouldBindJSON(&term); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{})
		return
	}

	if err := ctrl.Service.UpdateTerm(&term); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update term",
		})
		return
	}

	c.JSON(http.StatusOK, term)
}

func (ctrl *TermController) DeleteTerm(c *gin.Context) {
	err := ctrl.Service.DeleteTerm(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete term",
		})
		return
	}

	c.JSON(http.StatusOK, "term deleted")
}
