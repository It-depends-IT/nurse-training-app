package controllers

import (
	"backend/auth/dto"
	"backend/auth/services"
	"context"
)

type PasswordResetController struct {
	Service *services.PasswordResetService
}

func NewPasswordResetController(service *services.PasswordResetService) *PasswordResetController {
	return &PasswordResetController{
		Service: service,
	}
}

func (ctrl *PasswordResetController) ForgotPassword(ctx context.Context, in *dto.ForgotPasswordInput) (*struct{}, error) {
	if err := ctrl.Service.ForgotPassword(ctx, in.Body.Email, in.Origin); err != nil {
		return nil, authError(err)
	}

	return nil, nil
}

func (ctrl *PasswordResetController) ResetPassword(ctx context.Context, in *dto.BodyInput[dto.ResetPasswordRequest]) (*struct{}, error) {
	if err := ctrl.Service.ResetPassword(ctx, in.Body.Token, in.Body.Password, in.Body.PasswordConfirmation); err != nil {
		return nil, authError(err)
	}

	return nil, nil
}
