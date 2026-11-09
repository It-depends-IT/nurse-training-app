package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
)

type TermService struct {
	Repo *repositories.TermRepository
}

func NewTermService(repo *repositories.TermRepository) *TermService {
	return &TermService{
		Repo: repo,
	}
}

func (s *TermService) GetTerms() (any, error) {
	return s.Repo.GetTerms()
}

func (s *TermService) GetTerm(id string) (any, error) {
	return s.Repo.GetTerm(id)
}

func (s *TermService) CreateTerm(term *models.Term) error {
	return s.Repo.CreateTerm(term)
}

func (s *TermService) UpdateTerm(term *models.Term) error {
	return s.Repo.UpdateTerm(term)
}

func (s *TermService) DeleteTerm(id string) error {
	return s.Repo.DeleteTerm(id)
}
