package controllers

import (
	"backend/cms/services"
	"backend/shared/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CompanyDepartmentController struct {
	Service *services.CompanyDepartmentService
}

func NewCompanyDepartmentController(service *services.CompanyDepartmentService) *CompanyDepartmentController {
	return &CompanyDepartmentController{
		Service: service,
	}
}

func (ctrl *CompanyDepartmentController) GetCompanyDepartments(c *gin.Context) {
	departments, err := ctrl.Service.GetCompanyDepartments()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve company departments",
		})
		return
	}

	c.JSON(http.StatusOK, departments)
}

func (ctrl *CompanyDepartmentController) GetCompanyDepartment(c *gin.Context) {
	department, err := ctrl.Service.GetCompanyDepartment(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve company department",
		})
		return
	}

	c.JSON(http.StatusOK, department)
}

func (ctrl *CompanyDepartmentController) PostCompanyDepartment(c *gin.Context) {
	var department models.CompanyDepartment

	if err := c.ShouldBindJSON(&department); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to create company department",
		})
		return
	}

	if err := ctrl.Service.CreateCompanyDepartment(&department); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}

	c.JSON(http.StatusOK, department)
}

func (ctrl *CompanyDepartmentController) UpdateCompanyDepartment(c *gin.Context) {
	var department models.CompanyDepartment

	if err := c.ShouldBindJSON(&department); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{})
		return
	}

	if err := ctrl.Service.UpdateCompanyDepartment(&department); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update company department",
		})
		return
	}

	c.JSON(http.StatusOK, department)
}

func (ctrl *CompanyDepartmentController) DeleteCompanyDepartment(c *gin.Context) {
	err := ctrl.Service.DeleteCompanyDepartment(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete company department",
		})
		return
	}

	c.JSON(http.StatusOK, "company department deleted")
}
