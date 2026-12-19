package services

import (
	"backend/queue-worker/repositories"
	"backend/shared/models"
	"backend/shared/resilience"
	"backend/shared/storage"
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"log/slog"
	"math"

	"github.com/google/uuid"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	maxLogoPixels    = 40_000_000
	maxLogoWidth     = 1000
	maxLogoHeight    = 300
	minTitleContrast = 3
)

var (
	defaultCertificateColor = rgb{31, 78, 121}
	darkTextColor           = gray(31)
)

type rgb struct{ r, g, b int }

func gray(level int) rgb { return rgb{level, level, level} }

func (c rgb) tint(strength float64) rgb {
	mix := func(channel int) int { return 255 - int(float64(255-channel)*strength) }
	return rgb{mix(c.r), mix(c.g), mix(c.b)}
}

type companyBranding struct {
	Primary   rgb
	Secondary rgb
	Logo      []byte
}

func defaultBranding() companyBranding {
	return companyBranding{Primary: defaultCertificateColor, Secondary: defaultCertificateColor}
}

func (b companyBranding) titleColor() rgb {
	for _, color := range []rgb{b.Primary, b.Secondary} {
		if contrastWithWhite(color) >= minTitleContrast {
			return color
		}
	}
	return darkTextColor
}

// BrandingLoader loads the colors and logo a company styles its certificates and emails with.
type BrandingLoader struct {
	Repo   *repositories.CompanyBrandingRepository
	Logos  LogoStorage
	Logger *slog.Logger
	db     *resilience.Guard
}

func NewBrandingLoader(
	repo *repositories.CompanyBrandingRepository,
	logos LogoStorage,
	logger *slog.Logger,
	db *resilience.Guard,
) *BrandingLoader {
	return &BrandingLoader{Repo: repo, Logos: logos, Logger: logger, db: db}
}

// Load returns the company's branding, or the default branding when the company has none.
// A logo that is missing or can't be used is left out.
func (l *BrandingLoader) Load(ctx context.Context, companyUUID uuid.UUID) (companyBranding, error) {
	result := defaultBranding()

	branding, err := resilience.Get(ctx, l.db, func(ctx context.Context) (*models.CompanyBranding, error) {
		return l.Repo.GetCompanyBranding(ctx, companyUUID)
	})
	if err != nil {
		return result, fmt.Errorf("get company branding: %w", err)
	}
	if branding == nil {
		return result, nil
	}

	result.Primary = parseHexColor(branding.PrimaryColor, defaultCertificateColor)
	result.Secondary = parseHexColor(branding.SecondaryColor, result.Primary)

	asset := branding.LogoAsset
	if asset == nil || asset.Path == nil {
		return result, nil
	}

	logger := l.Logger.With("company_uuid", companyUUID, "asset_uuid", asset.UUID)

	data, err := l.Logos.Get(ctx, *asset.Path)
	if errors.Is(err, storage.ErrNotFound) {
		logger.Warn("company logo not found, leaving it out")
		return result, nil
	}
	if err != nil {
		return result, fmt.Errorf("get company logo: %w", err)
	}

	logo, err := convertLogo(data)
	if err != nil {
		logger.Warn("company logo can't be used, leaving it out", "error", err)
		return result, nil
	}

	result.Logo = logo
	return result, nil
}

// ForEmail is Load for emails: they are sent without the company's styling when
// it can't be loaded, rather than not at all.
func (l *BrandingLoader) ForEmail(ctx context.Context, companyUUID uuid.UUID) companyBranding {
	branding, err := l.Load(ctx, companyUUID)
	if err != nil {
		l.Logger.Warn("company branding can't be loaded, sending the email without it",
			"company_uuid", companyUUID, "error", err)
		return defaultBranding()
	}
	return branding
}

// convertLogo turns logo into an 8-bit PNG
func convertLogo(data []byte) ([]byte, error) {
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("read logo size: %w", err)
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > maxLogoPixels/config.Height {
		return nil, fmt.Errorf("unsupported logo size %dx%d", config.Width, config.Height)
	}

	source, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode logo: %w", err)
	}

	bounds := source.Bounds()
	width, height := float64(bounds.Dx()), float64(bounds.Dy())
	scale := min(1, maxLogoWidth/width, maxLogoHeight/height)
	logo := image.NewNRGBA(image.Rect(0, 0, max(1, int(width*scale)), max(1, int(height*scale))))
	draw.CatmullRom.Scale(logo, logo.Bounds(), source, bounds, draw.Src, nil)

	var buf bytes.Buffer
	if err := png.Encode(&buf, logo); err != nil {
		return nil, fmt.Errorf("encode logo: %w", err)
	}

	return buf.Bytes(), nil
}

func parseHexColor(value string, fallback rgb) rgb {
	var color rgb
	if _, err := fmt.Sscanf(value, "#%02x%02x%02x", &color.r, &color.g, &color.b); err != nil {
		return fallback
	}
	return color
}

func contrastWithWhite(color rgb) float64 {
	linear := func(channel int) float64 {
		value := float64(channel) / 255
		if value <= 0.04045 {
			return value / 12.92
		}
		return math.Pow((value+0.055)/1.055, 2.4)
	}
	luminance := 0.2126*linear(color.r) + 0.7152*linear(color.g) + 0.0722*linear(color.b)
	return 1.05 / (luminance + 0.05)
}
