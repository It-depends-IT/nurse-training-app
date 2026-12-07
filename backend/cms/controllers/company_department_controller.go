package controllers

import (
	"backend/cms/dto"
	"backend/cms/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type CompanyDepartmentController struct {
	Service *services.CompanyDepartmentService
}

func NewCompanyDepartmentController(service *services.CompanyDepartmentService) *CompanyDepartmentController {
	return &CompanyDepartmentController{
		Service: service,
	}
}

func (ctrl *CompanyDepartmentController) GetCompanyDepartments(ctx context.Context, _ *struct{}) (*Output[[]models.CompanyDepartment], error) {
	companyDepartments, err := ctrl.Service.GetCompanyDepartments(permissions(ctx))
	if err != nil {
		return nil, dbError(err, "company department")
	}

	return output(companyDepartments), nil
}

func (ctrl *CompanyDepartmentController) GetCompanyDepartment(ctx context.Context, in *IDInput) (*Output[models.CompanyDepartment], error) {
	department, err := ctrl.Service.GetCompanyDepartment(permissions(ctx), in.ID)
	if err != nil {
		return nil, dbError(err, "company department")
	}

	return output(department), nil
}

func (ctrl *CompanyDepartmentController) PostCompanyDepartment(ctx context.Context, in *BodyInput[dto.CompanyDepartmentDto]) (*Output[models.CompanyDepartment], error) {
	department := in.Body.ToModel(uuid.Nil)

	if err := ctrl.Service.CreateCompanyDepartment(permissions(ctx), &department); err != nil {
		return nil, dbError(err, "company department")
	}

	return output(department), nil
}

func (ctrl *CompanyDepartmentController) UpdateCompanyDepartment(ctx context.Context, in *IDBodyInput[dto.CompanyDepartmentDto]) (*Output[models.CompanyDepartment], error) {
	department := in.Body.ToModel(in.ID)

	if err := ctrl.Service.UpdateCompanyDepartment(permissions(ctx), &department); err != nil {
		return nil, dbError(err, "company department")
	}

	return output(department), nil
}

func (ctrl *CompanyDepartmentController) DeleteCompanyDepartment(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteCompanyDepartment(permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "company department")
	}

	return nil, nil
}
