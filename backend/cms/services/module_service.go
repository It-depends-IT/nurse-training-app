package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
	"log/slog"

	"github.com/google/uuid"
)

type ModuleService struct {
	Repo         *repositories.ModuleRepository
	Certificates *CertificateService
	Logger       *slog.Logger
}

func NewModuleService(
	repo *repositories.ModuleRepository,
	certificates *CertificateService,
	logger *slog.Logger,
) *ModuleService {
	return &ModuleService{
		Repo:         repo,
		Certificates: certificates,
		Logger:       logger,
	}
}

func (s *ModuleService) GetModules() ([]models.Module, error) {
	return s.Repo.GetModules()
}

func (s *ModuleService) GetModule(id uuid.UUID) (models.Module, error) {
	return s.Repo.GetModule(id)
}

func (s *ModuleService) CreateModule(module *models.Module) error {
	return s.Repo.CreateModule(module)
}

func (s *ModuleService) UpdateModule(module *models.Module, issueExistingCertificates bool) error {
	if err := s.Repo.UpdateModule(module); err != nil {
		return err
	}

	if !issueExistingCertificates || !module.CertificateEnabled {
		return nil
	}

	issued, err := s.Certificates.IssueToCompletedUsers(module.UUID)
	if err != nil {
		s.Logger.Error("failed to issue certificates to users who completed the module",
			"error", err, "module_uuid", module.UUID, "issued", issued)
	}

	return nil
}

func (s *ModuleService) DeleteModule(id uuid.UUID) error {
	return s.Repo.DeleteModule(id)
}
