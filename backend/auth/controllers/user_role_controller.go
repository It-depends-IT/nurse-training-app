package controllers

import (
	"backend/auth/dto"
	"backend/auth/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type UserIDInput struct {
	CompanyID uuid.UUID `path:"companyId" doc:"Company UUID"`
	UserID    uuid.UUID `path:"userId" doc:"User UUID"`
}

type UserRoleIDInput struct {
	CompanyID uuid.UUID `path:"companyId" doc:"Company UUID"`
	UserID    uuid.UUID `path:"userId" doc:"User UUID"`
	RoleID    uuid.UUID `path:"roleId" doc:"Role UUID"`
}

type PostUserRoleInput struct {
	CompanyID uuid.UUID `path:"companyId" doc:"Company UUID"`
	UserID    uuid.UUID `path:"userId" doc:"User UUID"`
	Body      dto.UserRoleDto
}

type UserRoleController struct {
	Service *services.UserRoleService
}

func NewUserRoleController(service *services.UserRoleService) *UserRoleController {
	return &UserRoleController{
		Service: service,
	}
}

func (ctrl *UserRoleController) GetUserRoles(ctx context.Context, in *UserIDInput) (*Output[[]models.Role], error) {
	roles, err := ctrl.Service.GetUserRoles(currentAuth(ctx).Permissions, in.CompanyID, in.UserID)
	if err != nil {
		return nil, rbacError(err, "user role")
	}

	return output(roles), nil
}

func (ctrl *UserRoleController) PostUserRole(ctx context.Context, in *PostUserRoleInput) (*Output[models.UserRole], error) {
	userRole := in.Body.ToModel(in.UserID)

	if err := ctrl.Service.CreateUserRole(currentAuth(ctx).Permissions, in.CompanyID, &userRole); err != nil {
		return nil, rbacError(err, "user role")
	}

	return output(userRole), nil
}

func (ctrl *UserRoleController) DeleteUserRole(ctx context.Context, in *UserRoleIDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteUserRole(currentAuth(ctx).Permissions, in.CompanyID, in.UserID, in.RoleID); err != nil {
		return nil, rbacError(err, "user role")
	}

	return nil, nil
}
