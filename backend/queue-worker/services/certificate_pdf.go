package services

import (
	"backend/shared/models"
	"backend/shared/util"
	"bytes"
	_ "embed"
	"fmt"
	"strings"
	"unicode"

	"codeberg.org/go-pdf/fpdf"
	"golang.org/x/text/unicode/norm"
)

const certificateFont = "Inter"

var (
	//go:embed fonts/Inter-Regular.ttf
	interRegular []byte
	//go:embed fonts/Inter-Bold.ttf
	interBold []byte
)

const (
	bandWidth   = 12.0
	stripeWidth = 2.0

	contentLeft  = 34.0
	contentWidth = 229.0

	logoTop        = 20.0
	logoMaxWidth   = 80.0
	logoMaxHeight  = 24.0
	logoTextOffset = 12.0

	footerTop = 174.0
)

type certificatePage struct {
	pdf *fpdf.Fpdf
}

type textStyle struct {
	font     string
	size     float64
	minSize  float64
	maxLines int
	color    rgb
}

func renderCertificate(certificate models.ModuleCertificate, branding companyBranding) ([]byte, error) {
	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.SetTitle("Certificaat", true)
	pdf.SetMargins(0, 0, 0)
	pdf.SetCellMargin(0)
	pdf.SetAutoPageBreak(false, 0)
	pdf.AddUTF8FontFromBytes(certificateFont, "", interRegular)
	pdf.AddUTF8FontFromBytes(certificateFont, "B", interBold)
	pdf.AddPage()

	page := certificatePage{pdf: pdf}
	page.drawBackground(branding)

	offset := 0.0
	if branding.Logo != nil {
		page.drawLogo(branding.Logo)
		offset = logoTextOffset
	}

	label := textStyle{size: 13, minSize: 9, maxLines: 1, color: gray(110)}

	page.text(contentLeft, 38+offset, contentWidth, textStyle{font: "B", size: 44, minSize: 44, maxLines: 1, color: branding.titleColor()}, "Certificaat")
	page.fill(branding.Secondary)
	pdf.Rect(contentLeft, 57+offset, 26, 1.6, "F")

	page.text(contentLeft, 70+offset, contentWidth, label, "Dit certificaat wordt uitgereikt aan")
	page.text(contentLeft, 78+offset, contentWidth, textStyle{font: "B", size: 32, minSize: 14, maxLines: 1, color: gray(25)}, recipientName(*certificate.User))
	page.text(contentLeft, 101+offset, contentWidth, label, "voor het succesvol afronden van de module")
	page.text(contentLeft, 109+offset, contentWidth, textStyle{font: "B", size: 22, minSize: 10, maxLines: 2, color: gray(25)}, moduleTitle(*certificate.Module))

	page.drawFooter(certificate)

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("render certificate pdf: %w", err)
	}

	return buf.Bytes(), nil
}

func (p certificatePage) drawBackground(branding companyBranding) {
	width, height := p.pdf.GetPageSize()

	for _, circle := range []struct {
		radius float64
		color  rgb
	}{
		{82, branding.Primary.tint(0.07)},
		{58, branding.Primary.tint(0.16)},
		{34, branding.Primary},
	} {
		p.fill(circle.color)
		p.pdf.Circle(width, 0, circle.radius, "F")
	}

	p.fill(branding.Primary)
	p.pdf.Rect(0, 0, bandWidth, height, "F")
	p.fill(branding.Secondary)
	p.pdf.Rect(bandWidth, 0, stripeWidth, height, "F")
}

func (p certificatePage) drawLogo(logo []byte) {
	options := fpdf.ImageOptions{ImageType: "PNG"}
	info := p.pdf.RegisterImageOptionsReader("logo", options, bytes.NewReader(logo))
	if p.pdf.Err() {
		return
	}

	scale := min(logoMaxWidth/info.Width(), logoMaxHeight/info.Height())
	width, height := info.Width()*scale, info.Height()*scale

	p.pdf.ImageOptions("logo", contentLeft, logoTop+(logoMaxHeight-height)/2, width, height, false, options, 0, "")
}

func (p certificatePage) drawFooter(certificate models.ModuleCertificate) {
	p.pdf.SetDrawColor(220, 220, 220)
	p.pdf.SetLineWidth(0.3)
	p.pdf.Line(contentLeft, footerTop, contentLeft+contentWidth, footerTop)

	label := textStyle{size: 9, minSize: 9, maxLines: 1, color: gray(125)}
	field := func(x float64, width float64, maxLines int, name string, text string) {
		value := textStyle{size: 11, minSize: 8, maxLines: maxLines, color: gray(45)}
		p.text(x, footerTop+5, width, label, name)
		p.text(x, footerTop+10.5, width, value, text)
	}

	field(contentLeft, 40, 1, "Uitgereikt op", util.DutchDate(certificate.IssuedAt))
	issuerLeft := 46.0
	if certificate.ExpiresAt != nil {
		field(contentLeft+issuerLeft, 40, 1, "Geldig tot", util.DutchDate(*certificate.ExpiresAt))
		issuerLeft += 46
	}
	if issuer := issuerName(*certificate.Module); issuer != "" {
		field(contentLeft+issuerLeft, 134-issuerLeft, 2, "Uitgereikt door", issuer)
	}
	field(contentLeft+140, 89, 1, "Certificaatnummer", certificate.UUID.String())
}

func (p certificatePage) text(x float64, y float64, width float64, style textStyle, text string) {
	text = printableText(text)
	size := style.size
	p.pdf.SetFont(certificateFont, style.font, size)
	lines := p.pdf.SplitText(text, width)
	for size > style.minSize && len(lines) > style.maxLines {
		size--
		p.pdf.SetFontSize(size)
		lines = p.pdf.SplitText(text, width)
	}

	lineHeight := size * 0.43
	p.pdf.SetTextColor(style.color.r, style.color.g, style.color.b)
	for i, line := range lines {
		p.pdf.SetXY(x, y+float64(i)*lineHeight)
		p.pdf.CellFormat(width, lineHeight, line, "", 0, "L", false, 0, "")
	}
}

func printableText(text string) string {
	return strings.Map(func(r rune) rune {
		if r > 0xFFFF || unicode.In(r, unicode.Mn, unicode.Cf) {
			return -1
		}
		return r
	}, norm.NFC.String(text))
}

func (p certificatePage) fill(color rgb) {
	p.pdf.SetFillColor(color.r, color.g, color.b)
}

func recipientName(user models.User) string {
	switch {
	case user.NameFirst != nil && user.NameLast != nil:
		return *user.NameFirst + " " + *user.NameLast
	case user.NameFirst != nil:
		return *user.NameFirst
	case user.NameLast != nil:
		return *user.NameLast
	default:
		return user.Email
	}
}

func moduleTitle(module models.Module) string {
	if module.Title == nil || *module.Title == "" {
		return "Naamloze module"
	}
	return *module.Title
}

func issuerName(module models.Module) string {
	department := module.Department
	if department == nil || department.Company == nil || department.Company.Name == nil {
		return ""
	}

	issuer := *department.Company.Name
	if department.Name != nil {
		issuer = *department.Name + ", " + issuer
	}
	return issuer
}
