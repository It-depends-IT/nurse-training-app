package controllers

import (
	"backend/cms/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type UserDepartmentKey struct {
	UserID       uuid.UUID `path:"userId" doc:"User UUID"`
	DepartmentID uuid.UUID `path:"departmentId" doc:"Company department UUID"`
}

type UserDepartmentInput struct {
	UserUUID       uuid.UUID `json:"user_uuid"`
	DepartmentUUID uuid.UUID `json:"department_uuid"`
}

type UserDepartmentController struct {
	Service *services.UserDepartmentService
}

func NewUserDepartmentController(service *services.UserDepartmentService) *UserDepartmentController {
	return &UserDepartmentController{
		Service: service,
	}
}

func (ctrl *UserDepartmentController) GetUserDepartments(ctx context.Context, _ *struct{}) (*Output[[]models.UserDepartment], error) {
	departments, err := ctrl.Service.GetUserDepartments(permissions(ctx))
	if err != nil {
		return nil, dbError(err, "user department")
	}

	return output(departments), nil
}

func (ctrl *UserDepartmentController) GetUserDepartmentByID(ctx context.Context, in *UserDepartmentKey) (*Output[models.UserDepartment], error) {
	department, err := ctrl.Service.GetUserDepartmentByID(permissions(ctx), in.UserID, in.DepartmentID)
	if err != nil {
		return nil, dbError(err, "user department")
	}

	return output(department), nil
}

func (ctrl *UserDepartmentController) PostUserDepartment(ctx context.Context, in *BodyInput[UserDepartmentInput]) (*Output[models.UserDepartment], error) {
	department := models.UserDepartment{
		UserUUID:       in.Body.UserUUID,
		DepartmentUUID: in.Body.DepartmentUUID,
	}

	if err := ctrl.Service.CreateUserDepartment(permissions(ctx), &department); err != nil {
		return nil, dbError(err, "user department")
	}

	return output(department), nil
}

func (ctrl *UserDepartmentController) DeleteUserDepartment(ctx context.Context, in *UserDepartmentKey) (*struct{}, error) {
	if err := ctrl.Service.DeleteUserDepartment(permissions(ctx), in.UserID, in.DepartmentID); err != nil {
		return nil, dbError(err, "user department")
	}

	return nil, nil
}
