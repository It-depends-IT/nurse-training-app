package controllers

import (
	"backend/cms/services"
	"backend/shared/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type OptionController struct {
	Service *services.OptionService
}

func NewOptionController(service *services.OptionService) *OptionController {
	return &OptionController{
		Service: service,
	}
}

func (ctrl *OptionController) GetOptions(c *gin.Context) {
	options, err := ctrl.Service.GetOptions()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve options",
		})
		return
	}

	c.JSON(http.StatusOK, options)
}

func (ctrl *OptionController) GetOption(c *gin.Context) {
	option, err := ctrl.Service.GetOption(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve option",
		})
		return
	}

	c.JSON(http.StatusOK, option)
}

func (ctrl *OptionController) PostOption(c *gin.Context) {
	var option models.Option

	if err := c.ShouldBindJSON(&option); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to create option",
		})
		return
	}

	if err := ctrl.Service.CreateOption(&option); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}

	c.JSON(http.StatusOK, option)
}

func (ctrl *OptionController) UpdateOption(c *gin.Context) {
	var option models.Option

	if err := c.ShouldBindJSON(&option); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{})
		return
	}

	if err := ctrl.Service.UpdateOption(&option); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update option",
		})
		return
	}

	c.JSON(http.StatusOK, option)
}

func (ctrl *OptionController) DeleteOption(c *gin.Context) {
	err := ctrl.Service.DeleteOption(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete option",
		})
		return
	}

	c.JSON(http.StatusOK, "option deleted")
}
