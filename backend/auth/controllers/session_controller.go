package controllers

import (
	"backend/auth/dto"
	"backend/auth/services"
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SessionController struct {
	Service *services.SessionService
}

func NewSessionController(service *services.SessionService) *SessionController {
	return &SessionController{
		Service: service,
	}
}

func (ctrl *SessionController) GetSessions(ctx context.Context, _ *struct{}) (*dto.Output[[]dto.SessionDto], error) {
	auth := currentAuth(ctx)

	sessions, err := ctrl.Service.GetSessions(auth.User.UUID)
	if err != nil {
		return nil, sessionError(err)
	}

	currentId, _ := uuid.Parse(auth.Claims.ID)
	result := make([]dto.SessionDto, len(sessions))
	for i, session := range sessions {
		result[i] = dto.NewSessionDto(session, currentId)
	}

	return output(result), nil
}

func (ctrl *SessionController) DeleteSession(ctx context.Context, in *dto.IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteSession(ctx, currentAuth(ctx).User.UUID, in.ID); err != nil {
		return nil, sessionError(err)
	}

	return nil, nil
}

func sessionError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return huma.Error404NotFound("session not found")
	}
	return authError(err)
}
