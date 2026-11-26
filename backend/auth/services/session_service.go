package services

import (
	"backend/auth/repositories"
	"backend/shared/models"
	"time"

	"github.com/google/uuid"
)

type SessionService struct {
	Repo *repositories.SessionRepository
}

func NewSessionService(repo *repositories.SessionRepository) *SessionService {
	return &SessionService{
		Repo: repo,
	}
}

func (s *SessionService) GetSessions(userId uuid.UUID) ([]models.Token, error) {
	return s.Repo.GetSessions(userId, time.Now().UTC())
}

func (s *SessionService) DeleteSession(userId uuid.UUID, id uuid.UUID) error {
	return s.Repo.RevokeSession(userId, id, time.Now().UTC())
}
