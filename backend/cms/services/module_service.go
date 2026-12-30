package services

import (
	"backend/cms/dto"
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"
	"context"
	"log/slog"

	"github.com/google/uuid"
	"gorm.io/gorm"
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

func (s *ModuleService) GetModules(permissions rbac.Permissions, params *dto.GetModulesParams) ([]models.Module, error) {
	return s.Repo.GetModules(permissions, params)
}

func (s *ModuleService) GetModule(permissions rbac.Permissions, id uuid.UUID) (models.Module, error) {
	return s.Repo.GetModule(permissions, id)
}

func (s *ModuleService) CreateModule(ctx context.Context, permissions rbac.Permissions, module *models.Module) (models.Module, error) {
	if err := s.Repo.CreateModule(ctx, permissions, module); err != nil {
		return models.Module{}, err
	}

	return s.Repo.GetModule(permissions, module.UUID)
}

func (s *ModuleService) CreateModuleWithTx(tx *gorm.DB, permissions rbac.Permissions, module *models.Module) error {
	return s.Repo.CreateModuleWithTx(tx, permissions, module)
}

func (s *ModuleService) UpdateModule(ctx context.Context, permissions rbac.Permissions, module *models.Module, issueExistingCertificates bool) (models.Module, error) {
	if err := s.Repo.UpdateModule(ctx, permissions, module); err != nil {
		return models.Module{}, err
	}

	if !issueExistingCertificates || !module.CertificateEnabled {
		return s.Repo.GetModule(permissions, module.UUID)
	}

	issued, err := s.Certificates.IssueToCompletedUsers(context.WithoutCancel(ctx), *module)
	if err != nil {
		s.Logger.Error("failed to issue certificates to users who completed the module",
			"error", err, "module_uuid", module.UUID, "issued", issued)
	}

	return s.Repo.GetModule(permissions, module.UUID)
}

func (s *ModuleService) DeleteModule(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteModule(ctx, permissions, id)
}
