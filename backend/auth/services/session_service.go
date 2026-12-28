package services

import (
	"backend/auth/repositories"
	"backend/shared/authtoken"
	"backend/shared/models"
	"context"
	"time"

	"github.com/google/uuid"
)

type SessionService struct {
	Repo   *repositories.SessionRepository
	Tokens *authtoken.Manager
}

func NewSessionService(repo *repositories.SessionRepository, tokens *authtoken.Manager) *SessionService {
	return &SessionService{
		Repo:   repo,
		Tokens: tokens,
	}
}

func (s *SessionService) GetSessions(userId uuid.UUID) ([]models.Token, error) {
	return s.Repo.GetSessions(userId, time.Now().UTC())
}

func (s *SessionService) DeleteSession(ctx context.Context, userId uuid.UUID, id uuid.UUID) error {
	if err := s.Repo.RevokeSession(ctx, userId, id, time.Now().UTC()); err != nil {
		return err
	}
	s.Tokens.ForgetSession(ctx, id)
	return nil
}
