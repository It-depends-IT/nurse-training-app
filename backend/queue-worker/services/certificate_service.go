package services

import (
	"backend/queue-worker/mailer"
	"backend/queue-worker/repositories"
	"backend/shared/models"
	"backend/shared/resilience"
	"backend/shared/storage"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	certificateCollection  = "certificates"
	certificateContentType = "application/pdf"
	certificateFilename    = "certificaat.pdf"
)

var ErrCertificateNotFound = errors.New("certificate not found")

var databasePolicy = resilience.Options{
	Timeout:          15 * time.Second,
	MaxRetries:       3,
	Backoff:          500 * time.Millisecond,
	MaxBackoff:       5 * time.Second,
	FailureThreshold: 5,
	OpenDelay:        15 * time.Second,
	IsFailure:        func(err error) bool { return !errors.Is(err, gorm.ErrRecordNotFound) },
}

type CertificateMailer interface {
	Send(ctx context.Context, message mailer.Message) error
	Available() bool
	WaitUntilAvailable(ctx context.Context) error
}

type CertificateStorage interface {
	Put(ctx context.Context, key string, contentType string, data []byte) error
	Get(ctx context.Context, key string) ([]byte, error)
	Available() bool
	WaitUntilAvailable(ctx context.Context) error
}

type CertificateService struct {
	Repo    *repositories.CertificateRepository
	Storage CertificateStorage
	Mailer  CertificateMailer
	db      *resilience.Guard
}

func NewCertificateService(
	repo *repositories.CertificateRepository,
	storage CertificateStorage,
	mailer CertificateMailer,
	logger *slog.Logger,
) *CertificateService {
	return &CertificateService{
		Repo:    repo,
		Storage: storage,
		Mailer:  mailer,
		db:      resilience.NewGuard("database", logger, databasePolicy),
	}
}

func (s *CertificateService) Ready() bool {
	return s.db.Available() && s.Storage.Available() && s.Mailer.Available()
}

func (s *CertificateService) WaitUntilReady(ctx context.Context) error {
	for _, wait := range []func(context.Context) error{
		s.db.WaitUntilAvailable,
		s.Storage.WaitUntilAvailable,
		s.Mailer.WaitUntilAvailable,
	} {
		if err := wait(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (s *CertificateService) SendCertificate(ctx context.Context, id uuid.UUID) (bool, error) {
	certificate, err := resilience.Get(ctx, s.db, func(ctx context.Context) (models.ModuleCertificate, error) {
		return s.Repo.GetCertificate(ctx, id)
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, ErrCertificateNotFound
	}
	if err != nil {
		return false, fmt.Errorf("get certificate: %w", err)
	}

	if certificate.SentAt != nil {
		return false, nil
	}

	pdf, err := s.storedPDF(ctx, certificate)
	if err != nil {
		return false, err
	}

	if err := s.Mailer.Send(ctx, certificateEmail(certificate, pdf)); err != nil {
		return false, err
	}

	err = s.db.Run(ctx, func(ctx context.Context) error {
		return s.Repo.MarkCertificateSent(ctx, id, time.Now().UTC())
	})
	if err != nil {
		return true, fmt.Errorf("mark certificate as sent: %w", err)
	}

	return true, nil
}

func (s *CertificateService) storedPDF(ctx context.Context, certificate models.ModuleCertificate) ([]byte, error) {
	key := certificateCollection + "/" + certificate.UUID.String() + ".pdf"
	if certificate.Asset != nil && certificate.Asset.Path != nil {
		key = *certificate.Asset.Path

		pdf, err := s.Storage.Get(ctx, key)
		if err == nil {
			return pdf, nil
		}
		if !errors.Is(err, storage.ErrNotFound) {
			return nil, fmt.Errorf("get stored certificate: %w", err)
		}
	}

	pdf, err := renderCertificate(certificate)
	if err != nil {
		return nil, err
	}

	if err := s.Storage.Put(ctx, key, certificateContentType, pdf); err != nil {
		return nil, fmt.Errorf("store certificate: %w", err)
	}

	if certificate.Asset != nil {
		return pdf, nil
	}

	size := int32(len(pdf))
	model := models.ModuleCertificate{}.TableName()
	asset := models.Asset{
		UUID:       uuid.New(),
		Collection: ptr(certificateCollection),
		Filename:   ptr(certificateFilename),
		Path:       &key,
		Mimetype:   ptr(certificateContentType),
		Size:       &size,
		Model:      &model,
		ModelID:    &certificate.UUID,
	}
	err = s.db.Run(ctx, func(ctx context.Context) error {
		return s.Repo.CreateCertificateAsset(ctx, certificate.UUID, &asset)
	})
	if err != nil {
		return nil, fmt.Errorf("save certificate asset: %w", err)
	}

	return pdf, nil
}

func ptr[T any](v T) *T { return &v }

func certificateEmail(certificate models.ModuleCertificate, pdf []byte) mailer.Message {
	user := *certificate.User
	title := moduleTitle(*certificate.Module)

	greeting := "Beste cursist"
	if user.NameFirst != nil {
		greeting = "Beste " + *user.NameFirst
	}

	body := strings.Join([]string{
		greeting + ",",
		"",
		fmt.Sprintf("Gefeliciteerd met het afronden van de module \"%s\".", title),
		"Uw certificaat vindt u in de bijlage van deze e-mail. U kunt het ook terugvinden in uw account.",
		"",
		"Certificaatnummer: " + certificate.UUID.String(),
	}, "\n")

	return mailer.Message{
		ToName:    recipientName(user),
		ToAddress: user.Email,
		Subject:   "Uw certificaat voor " + title,
		Body:      body,
		Attachments: []mailer.Attachment{{
			Name:        certificateFilename,
			ContentType: certificateContentType,
			Data:        pdf,
		}},
	}
}
