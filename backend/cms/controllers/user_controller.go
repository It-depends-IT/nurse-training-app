package controllers

import (
	"backend/cms/dto"
	"backend/cms/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type UserController struct {
	Service *services.UserService
}

func NewUserController(service *services.UserService) *UserController {
	return &UserController{
		Service: service,
	}
}

func (ctrl *UserController) GetUsers(ctx context.Context, in *dto.GetUsersParams) (*Output[[]models.User], error) {
	users, err := ctrl.Service.GetUsers(permissions(ctx), in)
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

	createdUser, err := ctrl.Service.CreateUser(ctx, permissions(ctx), &user)
	if err != nil {
		return nil, dbError(err, "user")
	}

	return output(createdUser), nil
}

func (ctrl *UserController) UpdateUser(ctx context.Context, in *IDBodyInput[dto.UserDto]) (*Output[models.User], error) {
	user := in.Body.ToModel(in.ID)

	updatedUser, err := ctrl.Service.UpdateUser(ctx, permissions(ctx), &user)
	if err != nil {
		return nil, dbError(err, "user")
	}

	return output(updatedUser), nil
}

func (ctrl *UserController) DeleteUser(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteUser(ctx, permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "user")
	}

	return nil, nil
}
