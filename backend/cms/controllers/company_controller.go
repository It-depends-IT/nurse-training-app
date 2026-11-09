package controllers

import (
	"backend/cms/services"
	"backend/shared/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CompanyController struct {
	Service *services.CompanyService
}

func NewCompanyController(service *services.CompanyService) *CompanyController {
	return &CompanyController{
		Service: service,
	}
}

func (ctrl *CompanyController) GetCompanies(c *gin.Context) {
	companies, err := ctrl.Service.GetCompanies()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve companies",
		})
		return
	}

	c.JSON(http.StatusOK, companies)
}

func (ctrl *CompanyController) GetCompany(c *gin.Context) {
	company, err := ctrl.Service.GetCompany(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve company",
		})
		return
	}

	c.JSON(http.StatusOK, company)
}

func (ctrl *CompanyController) PostCompany(c *gin.Context) {
	var company models.Company

	if err := c.ShouldBindJSON(&company); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to create company",
		})
		return
	}

	if err := ctrl.Service.CreateCompany(&company); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}

	c.JSON(http.StatusOK, company)
}

func (ctrl *CompanyController) UpdateCompany(c *gin.Context) {
	var company models.Company

	if err := c.ShouldBindJSON(&company); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{})
		return
	}

	if err := ctrl.Service.UpdateCompany(&company); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update company",
		})
		return
	}

	c.JSON(http.StatusOK, company)
}

func (ctrl *CompanyController) DeleteCompany(c *gin.Context) {
	err := ctrl.Service.DeleteCompany(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete company",
		})
		return
	}

	c.JSON(http.StatusOK, "company deleted")
}
