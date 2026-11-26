package controllers

import (
	"backend/cms/dto"
	"backend/cms/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type UserInput struct {
	NameFirst   *string          `json:"name_first,omitempty" nullable:"true" maxLength:"255"`
	NameLast    *string          `json:"name_last,omitempty" nullable:"true" maxLength:"255"`
	Email       string           `json:"email" format:"email" maxLength:"255"`
	Status      enums.UserStatus `json:"status"`
	CompanyUUID uuid.UUID        `json:"company_uuid"`
}

func (in UserInput) model(id uuid.UUID) models.User {
	return models.User{
		UUID:        id,
		NameFirst:   in.NameFirst,
		NameLast:    in.NameLast,
		Email:       in.Email,
		Status:      in.Status,
		CompanyUUID: in.CompanyUUID,
	}
}

type UserController struct {
	Service *services.UserService
}

func NewUserController(service *services.UserService) *UserController {
	return &UserController{
		Service: service,
	}
}

func (ctrl *UserController) GetUsers(ctx context.Context, _ *struct{}) (*Output[[]models.User], error) {
	users, err := ctrl.Service.GetUsers(permissions(ctx))
	if err != nil {
		return nil, dbError(err, "user")
	}

	return output(users), nil
}

func (ctrl *UserController) GetUser(ctx context.Context, in *IDInput) (*Output[models.User], error) {
	user, err := ctrl.Service.GetUser(permissions(ctx), in.ID)
	if err != nil {
		return nil, dbError(err, "user")
	}

	return output(user), nil
}

func (ctrl *UserController) PostUser(ctx context.Context, in *BodyInput[dto.UserDto]) (*Output[models.User], error) {
	user := in.Body.ToModel(uuid.Nil)

	if err := ctrl.Service.CreateUser(permissions(ctx), &user); err != nil {
		return nil, dbError(err, "user")
	}

	return output(user), nil
}

func (ctrl *UserController) UpdateUser(ctx context.Context, in *IDBodyInput[dto.UserDto]) (*Output[models.User], error) {
	user := in.Body.ToModel(in.ID)

	if err := ctrl.Service.UpdateUser(permissions(ctx), &user); err != nil {
		return nil, dbError(err, "user")
	}

	return output(user), nil
}

func (ctrl *UserController) DeleteUser(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteUser(permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "user")
	}

	return nil, nil
}
