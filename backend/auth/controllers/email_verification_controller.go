package controllers

import (
	"backend/auth/dto"
	"backend/auth/services"
	"context"
)

type EmailVerificationController struct {
	Service *services.EmailVerificationService
}

func NewEmailVerificationController(service *services.EmailVerificationService) *EmailVerificationController {
	return &EmailVerificationController{
		Service: service,
	}
}

func (ctrl *EmailVerificationController) VerifyEmail(ctx context.Context, in *dto.BodyInput[dto.VerifyEmailRequest]) (*struct{}, error) {
	if err := ctrl.Service.VerifyEmail(ctx, in.Body.Token, in.Body.Password, in.Body.PasswordConfirmation); err != nil {
		return nil, authError(err)
	}

	return nil, nil
}

func (ctrl *EmailVerificationController) ResendEmailVerification(ctx context.Context, in *dto.ResendEmailVerificationInput) (*struct{}, error) {
	if err := ctrl.Service.ResendEmailVerification(ctx, in.Body.Email, in.Origin); err != nil {
		return nil, authError(err)
	}

	return nil, nil
}
