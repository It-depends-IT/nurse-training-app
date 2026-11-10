package services

import (
	"backend/cms/repositories"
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

func (s *TermService) GetTerms() ([]models.Term, error) {
	return s.Repo.GetTerms()
}

func (s *TermService) GetTerm(id uuid.UUID) (models.Term, error) {
	return s.Repo.GetTerm(id)
}

func (s *TermService) CreateTerm(term *models.Term) error {
	return s.Repo.CreateTerm(term)
}

func (s *TermService) UpdateTerm(term *models.Term) error {
	return s.Repo.UpdateTerm(term)
}

func (s *TermService) DeleteTerm(id uuid.UUID) error {
	return s.Repo.DeleteTerm(id)
}
