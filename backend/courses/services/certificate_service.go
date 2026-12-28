package services

import (
	"backend/courses/repositories"
	"backend/shared/models"
	"backend/shared/queue"
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

const publishTimeout = 5 * time.Second

type CertificatePublisher interface {
	PublishCertificate(ctx context.Context, message queue.CertificateMessage) error
}

type CertificateStorage interface {
	Get(ctx context.Context, key string) ([]byte, error)
}

type CertificateFile struct {
	Filename    string
	ContentType string
	Data        []byte
}

type CertificateService struct {
	Repo       *repositories.CertificateRepository
	ModuleRepo *repositories.ModuleRepository
	Publisher  CertificatePublisher
	Storage    CertificateStorage
}

func NewCertificateService(
	repo *repositories.CertificateRepository,
	moduleRepo *repositories.ModuleRepository,
	publisher CertificatePublisher,
	storage CertificateStorage,
) *CertificateService {
	return &CertificateService{
		Repo:       repo,
		ModuleRepo: moduleRepo,
		Publisher:  publisher,
		Storage:    storage,
	}
}

func (s *CertificateService) GetCertificates(userId uuid.UUID) ([]models.ModuleCertificate, error) {
	return s.Repo.GetCertificates(userId)
}

func (s *CertificateService) GetCertificate(userId uuid.UUID, id uuid.UUID) (models.ModuleCertificate, error) {
	return s.Repo.GetCertificate(userId, id)
}

func (s *CertificateService) GetCertificateFile(ctx context.Context, userId uuid.UUID, id uuid.UUID) (CertificateFile, error) {
	certificate, err := s.Repo.GetCertificateWithAsset(userId, id)
	if err != nil {
		return CertificateFile{}, err
	}

	asset := certificate.Asset
	if asset == nil || asset.Path == nil {
		return CertificateFile{}, ErrCertificatePending
	}

	data, err := s.Storage.Get(ctx, *asset.Path)
	if err != nil {
		return CertificateFile{}, fmt.Errorf("get certificate file: %w", err)
	}

	file := CertificateFile{
		Filename:    "certificaat.pdf",
		ContentType: "application/pdf",
		Data:        data,
	}
	if asset.Filename != nil {
		file.Filename = *asset.Filename
	}
	if asset.Mimetype != nil {
		file.ContentType = *asset.Mimetype
	}

	return file, nil
}

func (s *CertificateService) IssueIfModuleCompleted(ctx context.Context, userId uuid.UUID, moduleId uuid.UUID) error {
	module, err := s.ModuleRepo.GetModule(userId, moduleId)
	if err != nil {
		return fmt.Errorf("get module: %w", err)
	}

	if !module.CertificateEnabled {
		return nil
	}

	completed, err := s.Repo.IsModuleCompleted(userId, moduleId)
	if err != nil {
		return fmt.Errorf("check module completion: %w", err)
	}

	if !completed {
		return nil
	}

	issuedAt := time.Now().UTC()
	certificate := models.ModuleCertificate{
		UUID:       uuid.New(),
		UserUUID:   userId,
		ModuleUUID: moduleId,
		IssuedAt:   issuedAt,
		ExpiresAt:  module.CertificateExpiresAt(issuedAt),
	}

	created, err := s.Repo.CreateCertificate(ctx, &certificate)
	if err != nil {
		return fmt.Errorf("create certificate: %w", err)
	}

	if !created {
		return nil
	}

	publishCtx, cancel := context.WithTimeout(ctx, publishTimeout)
	defer cancel()

	err = s.Publisher.PublishCertificate(publishCtx, queue.CertificateMessage{
		CertificateUUID: certificate.UUID,
		UserUUID:        userId,
		ModuleUUID:      moduleId,
	})
	if err != nil {
		return fmt.Errorf("queue certificate %s, deferred to the reconciler: %w", certificate.UUID, err)
	}

	if err := s.Repo.MarkCertificateQueued(ctx, certificate.UUID, time.Now().UTC()); err != nil {
		return fmt.Errorf("mark certificate %s as queued: %w", certificate.UUID, err)
	}

	return nil
}
