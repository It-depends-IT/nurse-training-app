package services

import (
	"backend/courses/repositories"
	"backend/shared/models"

	"github.com/google/uuid"
)

type TermService struct {
	Repo *repositories.TermRepository
}

func NewTermService(repo *repositories.TermRepository) *TermService {
	return &TermService{
		Repo: repo,
	}
}

func (s *TermService) GetTerms(userId uuid.UUID, moduleId uuid.UUID, caseId uuid.UUID) ([]models.Term, error) {
	return s.Repo.GetTerms(userId, moduleId, caseId)
}
