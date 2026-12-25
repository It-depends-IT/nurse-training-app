package services

import (
	"backend/queue-worker/mailer"
	"backend/queue-worker/repositories"
	"backend/shared/cache"
	"backend/shared/models"
	"backend/shared/resilience"
	"backend/shared/storage"
	"backend/shared/util"
	"context"
	"errors"
	"fmt"
	"log/slog"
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

type LogoStorage interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Available() bool
	WaitUntilAvailable(ctx context.Context) error
}

type CertificateService struct {
	Repo     *repositories.CertificateRepository
	Branding *BrandingLoader
	Storage  CertificateStorage
	Mailer   CertificateMailer
	Logger   *slog.Logger
	Cache    *cache.Cache
	db       *resilience.Guard
}

func NewCertificateService(
	repo *repositories.CertificateRepository,
	branding *BrandingLoader,
	storage CertificateStorage,
	mailer CertificateMailer,
	logger *slog.Logger,
	db *resilience.Guard,
) *CertificateService {
	return &CertificateService{
		Repo:     repo,
		Branding: branding,
		Storage:  storage,
		Mailer:   mailer,
		Logger:   logger,
		db:       db,
	}
}

func (s *CertificateService) Ready() bool {
	return s.db.Available() && s.Storage.Available() && s.Branding.Logos.Available() && s.Mailer.Available()
}

func (s *CertificateService) WaitUntilReady(ctx context.Context) error {
	for _, wait := range []func(context.Context) error{
		s.db.WaitUntilAvailable,
		s.Storage.WaitUntilAvailable,
		s.Branding.Logos.WaitUntilAvailable,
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

	branding := s.Branding.ForEmail(ctx, certificate.User.CompanyUUID)
	message, err := certificateEmail(certificate, pdf, branding)
	if err != nil {
		return false, err
	}
	if err := s.Mailer.Send(ctx, message); err != nil {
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

	branding, err := s.Branding.Load(ctx, certificate.User.CompanyUUID)
	if err != nil {
		return nil, err
	}

	pdf, err := renderCertificate(certificate, branding)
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
	s.Cache.Bump(ctx, cache.User(certificate.UserUUID), cache.Activity)

	return pdf, nil
}

func ptr[T any](v T) *T { return &v }

func certificateEmail(certificate models.ModuleCertificate, pdf []byte, branding companyBranding) (mailer.Message, error) {
	user := *certificate.User
	title := moduleTitle(*certificate.Module)

	blocks := []emailBlock{
		paragraph(fmt.Sprintf("Gefeliciteerd met het afronden van de module \"%s\".", title)),
		paragraph("Uw certificaat vindt u in de bijlage van deze e-mail. U kunt het ook terugvinden in uw account."),
	}
	if certificate.ExpiresAt != nil {
		blocks = append(blocks, detail("Geldig tot", util.DutchDate(*certificate.ExpiresAt)))
	}
	blocks = append(blocks, detail("Certificaatnummer", certificate.UUID.String()))

	message, err := brandedEmail{
		To:       user,
		Subject:  "Uw certificaat voor " + title,
		Title:    "Gefeliciteerd!",
		Greeting: greeting(user, "Beste cursist"),
		Blocks:   blocks,
		Branding: branding,
	}.message()
	if err != nil {
		return mailer.Message{}, err
	}

	message.Attachments = append(message.Attachments, mailer.Attachment{
		Name:        certificateFilename,
		ContentType: certificateContentType,
		Data:        pdf,
	})
	return message, nil
}
