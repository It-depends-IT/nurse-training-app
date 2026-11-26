package controllers

import (
	"backend/auth/dto"
	"backend/auth/services"
	"backend/shared/models"
	"context"
	"errors"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

type RegisterRequest struct {
	Email     string  `json:"email" format:"email" maxLength:"255"`
	Password  string  `json:"password" minLength:"8" maxLength:"128"`
	NameFirst *string `json:"name_first,omitempty" nullable:"true" maxLength:"255"`
	NameLast  *string `json:"name_last,omitempty" nullable:"true" maxLength:"255"`
}

type LoginRequest struct {
	Email    string `json:"email" maxLength:"255"`
	Password string `json:"password" maxLength:"128"`
}

type LoginTwoFactorRequest struct {
	ChallengeToken string `json:"challenge_token" doc:"challenge_token from /login"`
	Code           string `json:"code" pattern:"^[0-9]{6}$" doc:"Current TOTP code"`
}

type LoginResponse struct {
	TwoFactorRequired bool                `json:"two_factor_required" doc:"Credentials were valid, but a TOTP code is needed. Send it with challenge_token to /login/2fa."`
	ChallengeToken    string              `json:"challenge_token,omitempty" doc:"Short-lived token for /login/2fa, set when two_factor_required is true"`
	User              *dto.CurrentUserDto `json:"user,omitempty"`
	ExpiresAt         *time.Time          `json:"expires_at,omitempty"`
	Token             string              `json:"token,omitempty" doc:"JWT, to send as a bearer token in the Authorization header"`
}

type CodeRequest struct {
	Code string `json:"code" pattern:"^[0-9]{6}$" doc:"Current TOTP code"`
}

type TOTPSetupResponse struct {
	Secret string `json:"secret" doc:"Base32 secret, for manual entry in an authenticator app"`
	URL    string `json:"url" doc:"otpauth:// URL, to render as a QR code"`
}

type AuthController struct {
	Service *services.AuthService
}

func NewAuthController(service *services.AuthService) *AuthController {
	return &AuthController{
		Service: service,
	}
}

func (ctrl *AuthController) Register(ctx context.Context, in *BodyInput[RegisterRequest]) (*Output[models.User], error) {
	user, err := ctrl.Service.Register(services.RegisterInput{
		Email:     in.Body.Email,
		Password:  in.Body.Password,
		NameFirst: in.Body.NameFirst,
		NameLast:  in.Body.NameLast,
	})
	if err != nil {
		return nil, authError(err)
	}

	return output(user), nil
}

func (ctrl *AuthController) Login(ctx context.Context, in *BodyInput[LoginRequest]) (*Output[LoginResponse], error) {
	result, err := ctrl.Service.Login(in.Body.Email, in.Body.Password)
	if err != nil {
		return nil, authError(err)
	}

	if result.TwoFactorRequired {
		return output(LoginResponse{TwoFactorRequired: true, ChallengeToken: result.ChallengeToken}), nil
	}

	return output(loginResponse(result)), nil
}

func (ctrl *AuthController) LoginTwoFactor(ctx context.Context, in *BodyInput[LoginTwoFactorRequest]) (*Output[LoginResponse], error) {
	result, err := ctrl.Service.LoginTwoFactor(in.Body.ChallengeToken, in.Body.Code)
	if err != nil {
		return nil, authError(err)
	}

	return output(loginResponse(result)), nil
}

func loginResponse(result services.LoginResult) LoginResponse {
	user := dto.NewCurrentUserDto(result.User, result.Permissions)

	return LoginResponse{
		User:      &user,
		ExpiresAt: &result.Claims.ExpiresAt.Time,
		Token:     result.Token,
	}
}

func (ctrl *AuthController) Logout(ctx context.Context, _ *struct{}) (*struct{}, error) {
	if err := ctrl.Service.Logout(currentAuth(ctx)); err != nil {
		return nil, authError(err)
	}

	return nil, nil
}

func (ctrl *AuthController) Me(ctx context.Context, _ *struct{}) (*Output[dto.CurrentUserDto], error) {
	auth := currentAuth(ctx)

	return output(dto.NewCurrentUserDto(auth.User, auth.Permissions)), nil
}

func (ctrl *AuthController) SetupTOTP(ctx context.Context, _ *struct{}) (*Output[TOTPSetupResponse], error) {
	setup, err := ctrl.Service.SetupTOTP(currentAuth(ctx).User)
	if err != nil {
		return nil, authError(err)
	}

	return output(TOTPSetupResponse{Secret: setup.Secret, URL: setup.URL}), nil
}

func (ctrl *AuthController) EnableTOTP(ctx context.Context, in *BodyInput[CodeRequest]) (*struct{}, error) {
	if err := ctrl.Service.EnableTOTP(currentAuth(ctx).User, in.Body.Code); err != nil {
		return nil, totpCodeError(err)
	}

	return nil, nil
}

func (ctrl *AuthController) DisableTOTP(ctx context.Context, in *BodyInput[CodeRequest]) (*struct{}, error) {
	if err := ctrl.Service.DisableTOTP(currentAuth(ctx).User, in.Body.Code); err != nil {
		return nil, totpCodeError(err)
	}

	return nil, nil
}

func totpCodeError(err error) error {
	if errors.Is(err, services.ErrInvalidTOTP) {
		return huma.Error422UnprocessableEntity(err.Error())
	}
	return authError(err)
}
