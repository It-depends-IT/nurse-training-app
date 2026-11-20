package controllers

import (
	"backend/auth/services"
	"backend/shared/models"
	"context"
	"encoding/json"
	"errors"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-webauthn/webauthn/protocol"
	"gorm.io/gorm"
)

type BeginPasskeyRegistrationRequest struct {
	Password string `json:"password" maxLength:"128" doc:"The user's current password"`
	Code     string `json:"code" pattern:"^[0-9]{6}$" doc:"Current TOTP code"`
}

type BeginPasskeyRegistrationResponse struct {
	ChallengeToken string                       `json:"challenge_token" doc:"Short-lived token for /passkeys/register/finish"`
	Options        *protocol.CredentialCreation `json:"options" doc:"Options to pass to navigator.credentials.create()"`
}

type FinishPasskeyRegistrationRequest struct {
	ChallengeToken string          `json:"challenge_token" doc:"challenge_token from /passkeys/register/begin"`
	Name           string          `json:"name" minLength:"1" maxLength:"255" doc:"Name to recognise the passkey by, e.g. \"Work laptop\""`
	Credential     json.RawMessage `json:"credential" doc:"The PublicKeyCredential returned by navigator.credentials.create(), serialized with toJSON()"`
}

type BeginPasskeyLoginResponse struct {
	ChallengeToken string                        `json:"challenge_token" doc:"Short-lived token for /login/passkey/finish"`
	Options        *protocol.CredentialAssertion `json:"options" doc:"Options to pass to navigator.credentials.get()"`
}

type FinishPasskeyLoginRequest struct {
	ChallengeToken string          `json:"challenge_token" doc:"challenge_token from /login/passkey/begin"`
	Credential     json.RawMessage `json:"credential" doc:"The PublicKeyCredential returned by navigator.credentials.get(), serialized with toJSON()"`
}

type PasskeyController struct {
	Service *services.PasskeyService
}

func NewPasskeyController(service *services.PasskeyService) *PasskeyController {
	return &PasskeyController{
		Service: service,
	}
}

func (ctrl *PasskeyController) GetPasskeys(ctx context.Context, _ *struct{}) (*Output[[]models.Passkey], error) {
	passkeys, err := ctrl.Service.GetPasskeys(currentAuth(ctx).User)
	if err != nil {
		return nil, passkeyError(err)
	}

	return output(passkeys), nil
}

func (ctrl *PasskeyController) DeletePasskey(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeletePasskey(currentAuth(ctx).User, in.ID); err != nil {
		return nil, passkeyError(err)
	}

	return nil, nil
}

func (ctrl *PasskeyController) BeginPasskeyRegistration(ctx context.Context, in *BodyInput[BeginPasskeyRegistrationRequest]) (*Output[BeginPasskeyRegistrationResponse], error) {
	ceremony, err := ctrl.Service.BeginRegistration(currentAuth(ctx).User, in.Body.Password, in.Body.Code)
	if err != nil {
		return nil, passkeyError(err)
	}

	return output(BeginPasskeyRegistrationResponse{ChallengeToken: ceremony.Token, Options: ceremony.Options}), nil
}

func (ctrl *PasskeyController) FinishPasskeyRegistration(ctx context.Context, in *BodyInput[FinishPasskeyRegistrationRequest]) (*Output[models.Passkey], error) {
	passkey, err := ctrl.Service.FinishRegistration(currentAuth(ctx).User, in.Body.ChallengeToken, in.Body.Name, in.Body.Credential)
	if err != nil {
		return nil, passkeyError(err)
	}

	return output(passkey), nil
}

func (ctrl *PasskeyController) BeginPasskeyLogin(ctx context.Context, _ *struct{}) (*Output[BeginPasskeyLoginResponse], error) {
	ceremony, err := ctrl.Service.BeginLogin()
	if err != nil {
		return nil, authError(err)
	}

	return output(BeginPasskeyLoginResponse{ChallengeToken: ceremony.Token, Options: ceremony.Options}), nil
}

func (ctrl *PasskeyController) FinishPasskeyLogin(ctx context.Context, in *BodyInput[FinishPasskeyLoginRequest]) (*Output[LoginResponse], error) {
	result, err := ctrl.Service.FinishLogin(in.Body.ChallengeToken, in.Body.Credential)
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
