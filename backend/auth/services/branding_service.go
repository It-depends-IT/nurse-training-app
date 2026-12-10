package services

import (
	"backend/auth/repositories"
	"backend/shared/models"
	"backend/shared/storage"
	"context"
	"log/slog"
	"strconv"
	"time"

	"github.com/google/uuid"
)

const (
	logoLinkWindow = 10 * time.Minute
	logoLinkTTL    = 15 * time.Minute
)

var logoCacheControl = "public, max-age=" + strconv.Itoa(int((logoLinkTTL - logoLinkWindow).Seconds()))

type LogoLinkSigner interface {
	PresignGet(ctx context.Context, key string, opts storage.PresignGetOptions) (string, error)
}

type Branding struct {
	models.CompanyBranding
	LogoURL          *string
	LogoURLExpiresAt *time.Time
}

type BrandingService struct {
	Repo   *repositories.CompanyBrandingRepository
	Signer LogoLinkSigner
	Logger *slog.Logger

	now func() time.Time
}

func NewBrandingService(repo *repositories.CompanyBrandingRepository, signer LogoLinkSigner, logger *slog.Logger) *BrandingService {
	return &BrandingService{
		Repo:   repo,
		Signer: signer,
		Logger: logger,
		now:    time.Now,
	}
}

func (s *BrandingService) GetBranding(ctx context.Context, companyId uuid.UUID) (*Branding, error) {
	branding, err := s.Repo.GetCompanyBranding(companyId)
	if err != nil || branding == nil {
		return nil, err
	}

	result := &Branding{CompanyBranding: *branding}

	asset := branding.LogoAsset
	if asset == nil || asset.Path == nil {
		return result, nil
	}

	signedAt := s.now().UTC().Truncate(logoLinkWindow)
	url, err := s.Signer.PresignGet(ctx, *asset.Path, storage.PresignGetOptions{
		SignedAt:     signedAt,
		Expires:      logoLinkTTL,
		CacheControl: logoCacheControl,
	})
	if err != nil {
		s.Logger.Warn("failed to sign logo link", "company_uuid", companyId, "asset_uuid", asset.UUID, "error", err)
		return result, nil
	}

	expiresAt := signedAt.Add(logoLinkTTL)
	result.LogoURL = &url
	result.LogoURLExpiresAt = &expiresAt
	return result, nil
}
