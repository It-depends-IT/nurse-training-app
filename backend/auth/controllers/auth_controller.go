package controllers

import (
	"backend/auth/dto"
	"backend/auth/services"
	"backend/shared/httpapi"
	"backend/shared/models"
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type AuthController struct {
	Service *services.AuthService
}

func NewAuthController(service *services.AuthService) *AuthController {
	return &AuthController{
		Service: service,
	}
}

func (ctrl *AuthController) Register(ctx context.Context, in *dto.RegisterInput) (*dto.Output[models.User], error) {
	user, err := ctrl.Service.Register(ctx, services.RegisterInput{
		Email:     in.Body.Email,
		NameFirst: in.Body.NameFirst,
		NameLast:  in.Body.NameLast,
		Origin:    in.Origin,
	})
	if err != nil {
		return nil, authError(err)
	}

	return output(user), nil
}

func (ctrl *AuthController) Login(ctx context.Context, in *dto.BodyInput[dto.LoginRequest]) (*dto.LoginOutput, error) {
	result, err := ctrl.Service.Login(ctx, in.Body.Email, in.Body.Password, currentClient(ctx))
	if err != nil {
		return nil, authError(err)
	}

	if result.TwoFactorRequired {
		return &dto.LoginOutput{Body: dto.LoginResponse{TwoFactorRequired: true, ChallengeToken: result.ChallengeToken}}, nil
	}

	return loginOutput(result), nil
}

func (ctrl *AuthController) LoginTwoFactor(ctx context.Context, in *dto.BodyInput[dto.LoginTwoFactorRequest]) (*dto.LoginOutput, error) {
	result, err := ctrl.Service.LoginTwoFactor(ctx, in.Body.ChallengeToken, in.Body.Code, currentClient(ctx))
	if err != nil {
		return nil, authError(err)
	}

	return loginOutput(result), nil
}

func loginOutput(result services.LoginResult) *dto.LoginOutput {
	user := dto.NewCurrentUserDto(result.User, result.Permissions, brandingDto(result.Branding))
	expiresAt := result.Claims.ExpiresAt.Time

	return &dto.LoginOutput{
		SetCookie: []http.Cookie{httpapi.NewSessionCookie(result.Token, expiresAt)},
		Body: dto.LoginResponse{
			User:      &user,
			ExpiresAt: &expiresAt,
		},
	}
}

func (ctrl *AuthController) Logout(ctx context.Context, _ *struct{}) (*dto.LogoutOutput, error) {
	if err := ctrl.Service.Logout(ctx, currentAuth(ctx)); err != nil {
		return nil, authError(err)
	}

	return &dto.LogoutOutput{SetCookie: []http.Cookie{httpapi.ExpiredSessionCookie()}}, nil
}

func (ctrl *AuthController) Me(ctx context.Context, _ *struct{}) (*dto.Output[dto.CurrentUserDto], error) {
	auth := currentAuth(ctx)

	branding, err := ctrl.Service.Branding(auth.User)
	if err != nil {
		return nil, authError(err)
	}

	return output(dto.NewCurrentUserDto(auth.User, auth.Permissions, brandingDto(branding))), nil
}

func (ctrl *AuthController) SetupTOTP(ctx context.Context, _ *struct{}) (*dto.Output[dto.TOTPSetupResponse], error) {
	setup, err := ctrl.Service.SetupTOTP(ctx, currentAuth(ctx).User)
	if err != nil {
		return nil, authError(err)
	}

	return output(dto.TOTPSetupResponse{Secret: setup.Secret, URL: setup.URL}), nil
}

func (ctrl *AuthController) EnableTOTP(ctx context.Context, in *dto.BodyInput[dto.CodeRequest]) (*struct{}, error) {
	if err := ctrl.Service.EnableTOTP(ctx, currentAuth(ctx).User, in.Body.Code); err != nil {
		return nil, totpCodeError(err)
	}

	return nil, nil
}

func (ctrl *AuthController) DisableTOTP(ctx context.Context, in *dto.BodyInput[dto.CodeRequest]) (*struct{}, error) {
	if err := ctrl.Service.DisableTOTP(ctx, currentAuth(ctx).User, in.Body.Code); err != nil {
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

func brandingDto(branding *services.Branding) *dto.CompanyBrandingDto {
	if branding == nil {
		return nil
	}

	return &dto.CompanyBrandingDto{
		CompanyBranding: branding.CompanyBranding,
		LogoURL:         branding.LogoURL,
	}
}
