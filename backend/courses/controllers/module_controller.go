package controllers

import (
	"backend/courses/services"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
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
	id, err := uuid.Parse(c.Param("moduleId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid module id",
		})
		return
	}

	module, err := ctrl.Service.GetModule(id)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Module not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve module",
		})
		return
	}

	c.JSON(http.StatusOK, module)
}
