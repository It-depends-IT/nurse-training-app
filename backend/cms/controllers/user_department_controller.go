package controllers

import (
	"backend/cms/services"
	"backend/shared/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserDepartmentController struct {
	Service *services.UserDepartmentService
}

func NewUserDepartmentController(service *services.UserDepartmentService) *UserDepartmentController {
	return &UserDepartmentController{
		Service: service,
	}
}

func (ctrl *UserDepartmentController) GetUserDepartments(c *gin.Context) {
	departments, err := ctrl.Service.GetUserDepartments()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve user departments",
		})
		return
	}

	c.JSON(http.StatusOK, departments)
}

func (ctrl *UserDepartmentController) GetUserDepartmentByID(c *gin.Context) {
	userID := c.Param("user_id")
	departmentID := c.Param("department_id")

	department, err := ctrl.Service.GetUserDepartmentByID(userID, departmentID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve user department",
		})
		return
	}

	c.JSON(http.StatusOK, department)
}

func (ctrl *UserDepartmentController) PostUserDepartment(c *gin.Context) {
	var department models.UserDepartment

	if err := c.ShouldBindJSON(&department); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to bind JSON for user department",
		})
		return
	}

	if err := ctrl.Service.CreateUserDepartment(&department); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}

	c.JSON(http.StatusOK, department)
}

func (ctrl *UserDepartmentController) UpdateUserDepartment(c *gin.Context) {
	var department models.UserDepartment

	if err := c.ShouldBindJSON(&department); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{})
		return
	}

	if err := ctrl.Service.UpdateUserDepartment(&department); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update user department",
		})
		return
	}

	c.JSON(http.StatusOK, department)
}

func (ctrl *UserDepartmentController) DeleteUserDepartment(c *gin.Context) {
	userID := c.Param("user_id")
	departmentID := c.Param("department_id")

	err := ctrl.Service.DeleteUserDepartment(userID, departmentID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete user department",
		})
		return
	}

	c.JSON(http.StatusOK, "user department deleted")
}
