package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/queue"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

const publishTimeout = 5 * time.Second

type CertificatePublisher interface {
	PublishCertificate(ctx context.Context, message queue.CertificateMessage) error
}

type CertificateService struct {
	Repo      *repositories.CertificateRepository
	Publisher CertificatePublisher
}

func NewCertificateService(repo *repositories.CertificateRepository, publisher CertificatePublisher) *CertificateService {
	return &CertificateService{
		Repo:      repo,
		Publisher: publisher,
	}
}

func (s *CertificateService) IssueToCompletedUsers(ctx context.Context, module models.Module) (int, error) {
	userIds, err := s.Repo.GetUncertifiedCompletedUserIDs(module.UUID)
	if err != nil {
		return 0, fmt.Errorf("get completed users: %w", err)
	}

	issued := 0
	var errs []error
	for _, userId := range userIds {
		created, err := s.issue(ctx, userId, module)
		if err != nil {
			errs = append(errs, fmt.Errorf("user %s: %w", userId, err))
		}
		if created {
			issued++
		}
	}

	return issued, errors.Join(errs...)
}

func (s *CertificateService) issue(ctx context.Context, userId uuid.UUID, module models.Module) (bool, error) {
	issuedAt := time.Now().UTC()
	certificate := models.ModuleCertificate{
		UUID:       uuid.New(),
		UserUUID:   userId,
		ModuleUUID: moduleId,
		IssuedAt:   time.Now().UTC(),
		ModuleUUID: module.UUID,
		IssuedAt:   issuedAt,
	}

	created, err := s.Repo.CreateCertificate(ctx, &certificate)
	if err != nil {
		return false, fmt.Errorf("create certificate: %w", err)
	}

	if !created {
		return false, nil
	}

	publishCtx, cancel := context.WithTimeout(ctx, publishTimeout)
	defer cancel()

	err = s.Publisher.PublishCertificate(publishCtx, queue.CertificateMessage{
		CertificateUUID: certificate.UUID,
		UserUUID:        userId,
		ModuleUUID:      module.UUID,
	})
	if err != nil {
		return true, fmt.Errorf("queue certificate %s, deferred to the reconciler: %w", certificate.UUID, err)
	}

	if err := s.Repo.MarkCertificateQueued(ctx, certificate.UUID, time.Now().UTC()); err != nil {
		return true, fmt.Errorf("mark certificate %s as queued: %w", certificate.UUID, err)
	}

	return true, nil
}
