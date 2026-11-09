package controllers

import (
	"backend/cms/services"
	"backend/shared/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ModuleController struct {
	Service *services.ModuleService
}

func NewModuleController(service *services.ModuleService) *ModuleController {
	return &ModuleController{
		Service: service,
	}
}

func (ctrl *ModuleController) GetModules(c *gin.Context) {
	modules, err := ctrl.Service.GetModules()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve modules",
		})
		return
	}

	c.JSON(http.StatusOK, modules)
}

func (ctrl *ModuleController) GetModule(c *gin.Context) {
	module, err := ctrl.Service.GetModule(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve module",
		})
		return
	}

	c.JSON(http.StatusOK, module)
}

func (ctrl *ModuleController) PostModule(c *gin.Context) {
	var module models.Module

	if err := c.ShouldBindJSON(&module); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to create module",
		})
		return
	}

	if err := ctrl.Service.CreateModule(&module); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}

	c.JSON(http.StatusOK, module)
}

func (ctrl *ModuleController) UpdateModule(c *gin.Context) {
	var module models.Module

	if err := c.ShouldBindJSON(&module); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{})
		return
	}

	if err := ctrl.Service.UpdateModule(&module); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update module",
		})
		return
	}

	c.JSON(http.StatusOK, module)
}

func (ctrl *ModuleController) DeleteModule(c *gin.Context) {
	err := ctrl.Service.DeleteModule(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete module",
		})
		return
	}

	c.JSON(http.StatusOK, "module deleted")
}
