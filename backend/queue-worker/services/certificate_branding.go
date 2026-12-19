package services

import (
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
	"math"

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

type certificateBranding struct {
	Primary   rgb
	Secondary rgb
	Logo      []byte
}

func defaultCertificateBranding() certificateBranding {
	return certificateBranding{Primary: defaultCertificateColor, Secondary: defaultCertificateColor}
}

func (b certificateBranding) titleColor() rgb {
	for _, color := range []rgb{b.Primary, b.Secondary} {
		if contrastWithWhite(color) >= minTitleContrast {
			return color
		}
	}
	return darkTextColor
}

func (s *CertificateService) certificateBranding(ctx context.Context, user models.User) (certificateBranding, error) {
	result := defaultCertificateBranding()

	branding, err := resilience.Get(ctx, s.db, func(ctx context.Context) (*models.CompanyBranding, error) {
		return s.BrandingRepo.GetCompanyBranding(ctx, user.CompanyUUID)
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

	logger := s.Logger.With("company_uuid", user.CompanyUUID, "asset_uuid", asset.UUID)

	data, err := s.Logos.Get(ctx, *asset.Path)
	if errors.Is(err, storage.ErrNotFound) {
		logger.Warn("company logo not found, leaving it out of the certificate")
		return result, nil
	}
	if err != nil {
		return result, fmt.Errorf("get company logo: %w", err)
	}

	logo, err := convertLogo(data)
	if err != nil {
		logger.Warn("company logo can't be used, leaving it out of the certificate", "error", err)
		return result, nil
	}

	result.Logo = logo
	return result, nil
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
