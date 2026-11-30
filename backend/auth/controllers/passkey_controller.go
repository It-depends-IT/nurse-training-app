package controllers

import (
	"backend/auth/dto"
	"backend/auth/services"
	"backend/shared/models"
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

type PasskeyController struct {
	Service *services.PasskeyService
}

func NewPasskeyController(service *services.PasskeyService) *PasskeyController {
	return &PasskeyController{
		Service: service,
	}
}

func (ctrl *PasskeyController) GetPasskeys(ctx context.Context, _ *struct{}) (*dto.Output[[]models.Passkey], error) {
	passkeys, err := ctrl.Service.GetPasskeys(currentAuth(ctx).User)
	if err != nil {
		return nil, passkeyError(err)
	}

	return output(passkeys), nil
}

func (ctrl *PasskeyController) DeletePasskey(ctx context.Context, in *dto.IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeletePasskey(currentAuth(ctx).User, in.ID); err != nil {
		return nil, passkeyError(err)
	}

	return nil, nil
}

func (ctrl *PasskeyController) BeginPasskeyRegistration(ctx context.Context, in *dto.BodyInput[dto.BeginPasskeyRegistrationRequest]) (*dto.Output[dto.BeginPasskeyRegistrationResponse], error) {
	ceremony, err := ctrl.Service.BeginRegistration(currentAuth(ctx).User, in.Body.Password, in.Body.Code)
	if err != nil {
		return nil, passkeyError(err)
	}

	return output(dto.BeginPasskeyRegistrationResponse{ChallengeToken: ceremony.Token, Options: ceremony.Options}), nil
}

func (ctrl *PasskeyController) FinishPasskeyRegistration(ctx context.Context, in *dto.BodyInput[dto.FinishPasskeyRegistrationRequest]) (*dto.Output[models.Passkey], error) {
	passkey, err := ctrl.Service.FinishRegistration(currentAuth(ctx).User, in.Body.ChallengeToken, in.Body.Name, in.Body.Credential)
	if err != nil {
		return nil, passkeyError(err)
	}

	return output(passkey), nil
}

func (ctrl *PasskeyController) BeginPasskeyLogin(ctx context.Context, _ *struct{}) (*dto.Output[dto.BeginPasskeyLoginResponse], error) {
	ceremony, err := ctrl.Service.BeginLogin()
	if err != nil {
		return nil, authError(err)
	}

	return output(dto.BeginPasskeyLoginResponse{ChallengeToken: ceremony.Token, Options: ceremony.Options}), nil
}

func (ctrl *PasskeyController) FinishPasskeyLogin(ctx context.Context, in *dto.BodyInput[dto.FinishPasskeyLoginRequest]) (*dto.Output[dto.LoginResponse], error) {
	result, err := ctrl.Service.FinishLogin(in.Body.ChallengeToken, in.Body.Credential, currentClient(ctx))
	if err != nil {
		return nil, authError(err)
	}

	return output(loginResponse(result)), nil
}

func passkeyError(err error) error {
	switch {
	case errors.Is(err, services.ErrInvalidPassword),
		errors.Is(err, services.ErrInvalidTOTP),
		errors.Is(err, services.ErrInvalidPasskey),
		errors.Is(err, services.ErrInvalidPasskeyToken):
		return huma.Error422UnprocessableEntity(err.Error())
	case errors.Is(err, services.ErrPasskeyRequiresTOTP),
		errors.Is(err, services.ErrPasskeyAlreadyExists):
		return huma.Error409Conflict(err.Error())
	case errors.Is(err, gorm.ErrRecordNotFound):
		return huma.Error404NotFound("passkey not found")
	default:
		return authError(err)
	}
}
