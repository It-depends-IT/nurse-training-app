package services

import (
	"backend/shared/models"
	"bytes"
	"fmt"
	"time"
	_ "time/tzdata"

	"codeberg.org/go-pdf/fpdf"
)

const certificateFont = "Helvetica"

var certificateLocation = mustLoadLocation("Europe/Amsterdam")

func mustLoadLocation(name string) *time.Location {
	location, err := time.LoadLocation(name)
	if err != nil {
		panic(fmt.Sprintf("load time zone %s: %v", name, err))
	}
	return location
}

func renderCertificate(certificate models.ModuleCertificate) ([]byte, error) {
	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.SetTitle("Certificaat", true)
	pdf.SetMargins(0, 0, 0)
	pdf.SetAutoPageBreak(false, 0)
	pdf.AddPage()

	translate := pdf.UnicodeTranslatorFromDescriptor("")
	width, height := pdf.GetPageSize()

	pdf.SetDrawColor(31, 78, 121)
	pdf.SetLineWidth(2)
	pdf.Rect(10, 10, width-20, height-20, "D")
	pdf.SetLineWidth(0.4)
	pdf.Rect(15, 15, width-30, height-30, "D")

	line := func(y float64, style string, size float64, gray int, text string) {
		maxWidth := width - 60
		pdf.SetFont(certificateFont, style, size)
		for size > 8 && pdf.GetStringWidth(translate(text)) > maxWidth {
			size--
			pdf.SetFont(certificateFont, style, size)
		}

		pdf.SetTextColor(gray, gray, gray)
		pdf.SetXY(30, y)
		pdf.CellFormat(maxWidth, size*0.5, translate(text), "", 0, "C", false, 0, "")
	}

	pdf.SetTextColor(31, 78, 121)
	line(38, "B", 36, 31, "Certificaat")
	line(66, "", 14, 80, "Dit certificaat wordt uitgereikt aan")
	line(80, "B", 28, 20, recipientName(*certificate.User))
	line(102, "", 14, 80, "voor het met goed gevolg afronden van de module")
	line(116, "B", 22, 20, moduleTitle(*certificate.Module))

	if issuer := issuerName(*certificate.Module); issuer != "" {
		line(134, "I", 13, 80, issuer)
	}

	line(160, "", 12, 60, "Uitgereikt op "+dutchDate(certificate.IssuedAt))
	line(172, "", 9, 130, "Certificaatnummer: "+certificate.UUID.String())

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("render certificate pdf: %w", err)
	}

	return buf.Bytes(), nil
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

var dutchMonths = [...]string{
	"januari", "februari", "maart", "april", "mei", "juni",
	"juli", "augustus", "september", "oktober", "november", "december",
}

func dutchDate(t time.Time) string {
	t = t.In(certificateLocation)
	return fmt.Sprintf("%d %s %d", t.Day(), dutchMonths[t.Month()-1], t.Year())
}

func dutchDateTime(t time.Time) string {
	return dutchDate(t) + " " + t.In(certificateLocation).Format("15:04")
}
