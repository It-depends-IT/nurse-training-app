package controllers

import (
	"backend/cms/dto"
	"backend/cms/services"
	"backend/shared/cache"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type UserDepartmentController struct {
	Service *services.UserDepartmentService
}

func NewUserDepartmentController(service *services.UserDepartmentService) *UserDepartmentController {
	return &UserDepartmentController{
		Service: service,
	}
}

func (ctrl *UserDepartmentController) GetUserDepartments(ctx context.Context, in *dto.GetUserDepartmentsParams) (*Output[[]models.UserDepartment], error) {
	departments, err := ctrl.Service.GetUserDepartments(permissions(ctx), in)
	if err != nil {
		return nil, dbError(err, "user department")
	}

	return output(departments), nil
}

func (ctrl *UserDepartmentController) GetUserDepartmentByID(ctx context.Context, in *dto.UserDepartmentKey) (*Output[models.UserDepartment], error) {
	department, err := ctrl.Service.GetUserDepartmentByID(permissions(ctx), in.UserID, in.DepartmentID)
	if err != nil {
		return nil, dbError(err, "user department")
	}

	return output(department), nil
}

func (ctrl *UserDepartmentController) PostUserDepartment(ctx context.Context, in *BodyInput[dto.UserDepartmentInput]) (*Output[models.UserDepartment], error) {
	department := in.Body.ToModel(uuid.New())

	createdDepartment, err := ctrl.Service.CreateUserDepartment(ctx, permissions(ctx), &department)
	if err != nil {
		return nil, dbError(err, "user department")
	}
	cache.Changed(ctx, cache.User(createdDepartment.UserUUID))

	return output(createdDepartment), nil
}

func (ctrl *UserDepartmentController) DeleteUserDepartment(ctx context.Context, in *dto.UserDepartmentKey) (*struct{}, error) {
	if err := ctrl.Service.DeleteUserDepartment(ctx, permissions(ctx), in.UserID, in.DepartmentID); err != nil {
		return nil, dbError(err, "user department")
	}

	return nil, nil
}
