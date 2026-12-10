package services

import (
	"backend/auth/repositories"
	"backend/shared/models"
	"context"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	logoLinkTTL          = 15 * time.Minute
	logoLinkMinRemaining = 5 * time.Minute
)

type LogoLinkSigner interface {
	PresignGet(ctx context.Context, key string, ttl time.Duration) (string, error)
}

type Branding struct {
	models.CompanyBranding
	LogoURL          *string
	LogoURLExpiresAt *time.Time
}

type logoLink struct {
	url       string
	expiresAt time.Time
}

type BrandingService struct {
	Repo   *repositories.CompanyBrandingRepository
	Signer LogoLinkSigner
	Logger *slog.Logger

	now   func() time.Time
	mu    sync.Mutex
	links map[string]logoLink
}

func NewBrandingService(repo *repositories.CompanyBrandingRepository, signer LogoLinkSigner, logger *slog.Logger) *BrandingService {
	return &BrandingService{
		Repo:   repo,
		Signer: signer,
		Logger: logger,
		now:    time.Now,
		links:  map[string]logoLink{},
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

	link, err := s.logoLink(ctx, *asset)
	if err != nil {
		s.Logger.Warn("failed to sign logo link", "company_uuid", companyId, "asset_uuid", asset.UUID, "error", err)
		return result, nil
	}

	result.LogoURL = &link.url
	result.LogoURLExpiresAt = &link.expiresAt
	return result, nil
}

func (s *BrandingService) logoLink(ctx context.Context, asset models.Asset) (logoLink, error) {
	key := logoCacheKey(asset)
	now := s.now()

	s.mu.Lock()
	defer s.mu.Unlock()

	if link, ok := s.links[key]; ok && link.expiresAt.Sub(now) >= logoLinkMinRemaining {
		return link, nil
	}

	url, err := s.Signer.PresignGet(ctx, *asset.Path, logoLinkTTL)
	if err != nil {
		return logoLink{}, err
	}

	for k, link := range s.links {
		if link.expiresAt.Sub(now) < logoLinkMinRemaining {
			delete(s.links, k)
		}
	}

	link := logoLink{url: url, expiresAt: now.Add(logoLinkTTL)}
	s.links[key] = link
	return link, nil
}

func logoCacheKey(asset models.Asset) string {
	key := asset.UUID.String() + "|" + *asset.Path
	if asset.Size != nil {
		key += "|" + strconv.Itoa(int(*asset.Size))
	}
	if asset.Filename != nil {
		key += "|" + *asset.Filename
	}
	if asset.Mimetype != nil {
		key += "|" + *asset.Mimetype
	}
	return key
}
