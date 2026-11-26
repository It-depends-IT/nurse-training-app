package controllers

import (
	"backend/auth/dto"
	"backend/auth/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type CompanyIDInput struct {
	CompanyID uuid.UUID `path:"companyId" doc:"Company UUID"`
}

type RoleIDInput struct {
	CompanyID uuid.UUID `path:"companyId" doc:"Company UUID"`
	RoleID    uuid.UUID `path:"roleId" doc:"Role UUID"`
}

type PostRoleInput struct {
	CompanyID uuid.UUID `path:"companyId" doc:"Company UUID"`
	Body      dto.RoleDto
}

type UpdateRoleInput struct {
	CompanyID uuid.UUID `path:"companyId" doc:"Company UUID"`
	RoleID    uuid.UUID `path:"roleId" doc:"Role UUID"`
	Body      dto.RoleDto
}

type RoleController struct {
	Service *services.RoleService
}

func NewRoleController(service *services.RoleService) *RoleController {
	return &RoleController{
		Service: service,
	}
}

func (ctrl *RoleController) GetRoles(ctx context.Context, in *CompanyIDInput) (*Output[[]models.Role], error) {
	roles, err := ctrl.Service.GetRoles(currentAuth(ctx).Permissions, in.CompanyID)
	if err != nil {
		return nil, rbacError(err, "role")
	}

	return output(roles), nil
}

func (ctrl *RoleController) GetRole(ctx context.Context, in *RoleIDInput) (*Output[models.Role], error) {
	role, err := ctrl.Service.GetRole(currentAuth(ctx).Permissions, in.CompanyID, in.RoleID)
	if err != nil {
		return nil, rbacError(err, "role")
	}

	return output(role), nil
}

func (ctrl *RoleController) PostRole(ctx context.Context, in *PostRoleInput) (*Output[models.Role], error) {
	role := in.Body.ToModel(in.CompanyID, uuid.Nil)

	if err := ctrl.Service.CreateRole(currentAuth(ctx).Permissions, &role); err != nil {
		return nil, rbacError(err, "role")
	}

	return output(role), nil
}

func (ctrl *RoleController) UpdateRole(ctx context.Context, in *UpdateRoleInput) (*Output[models.Role], error) {
	role := in.Body.ToModel(in.CompanyID, in.RoleID)

	if err := ctrl.Service.UpdateRole(currentAuth(ctx).Permissions, &role); err != nil {
		return nil, rbacError(err, "role")
	}

	return ctrl.GetRole(ctx, &RoleIDInput{CompanyID: in.CompanyID, RoleID: in.RoleID})
}

func (ctrl *RoleController) DeleteRole(ctx context.Context, in *RoleIDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteRole(currentAuth(ctx).Permissions, in.CompanyID, in.RoleID); err != nil {
		return nil, rbacError(err, "role")
	}

	return nil, nil
}
