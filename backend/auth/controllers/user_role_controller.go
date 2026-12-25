package controllers

import (
	"backend/auth/dto"
	"backend/auth/services"
	"backend/shared/models"
	"context"
)

type UserRoleController struct {
	Service *services.UserRoleService
}

func NewUserRoleController(service *services.UserRoleService) *UserRoleController {
	return &UserRoleController{
		Service: service,
	}
}

func (ctrl *UserRoleController) GetUserRoles(ctx context.Context, in *dto.UserIDInput) (*dto.Output[[]models.Role], error) {
	roles, err := ctrl.Service.GetUserRoles(currentAuth(ctx).Permissions, in.CompanyID, in.UserID)
	if err != nil {
		return nil, rbacError(err, "user role")
	}

	return output(roles), nil
}

func (ctrl *UserRoleController) PostUserRole(ctx context.Context, in *dto.PostUserRoleInput) (*dto.Output[models.UserRole], error) {
	userRole := in.Body.ToModel(in.UserID)

	if err := ctrl.Service.CreateUserRole(ctx, currentAuth(ctx).Permissions, in.CompanyID, &userRole); err != nil {
		return nil, rbacError(err, "user role")
	}

	return output(userRole), nil
}

func (ctrl *UserRoleController) DeleteUserRole(ctx context.Context, in *dto.UserRoleIDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteUserRole(ctx, currentAuth(ctx).Permissions, in.CompanyID, in.UserID, in.RoleID); err != nil {
		return nil, rbacError(err, "user role")
	}

	return nil, nil
}
