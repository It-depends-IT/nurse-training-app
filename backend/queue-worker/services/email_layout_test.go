package services

import (
	"backend/queue-worker/mailer"
	"backend/queue-worker/repositories"
	"backend/shared/models"
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func testUser() *models.User {
	first, last, company := "Sanne", "de Vries", "Zorggroep Noord"
	return &models.User{
		Email:     "sanne@example.nl",
		NameFirst: &first,
		NameLast:  &last,
		Company:   &models.Company{Name: &company},
	}
}

func testLogo(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for x := range width {
		for y := range height {
			img.Set(x, y, color.NRGBA{R: 200, G: 30, B: 90, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func testBranding(t *testing.T) companyBranding {
	return companyBranding{Primary: rgb{200, 30, 90}, Secondary: rgb{20, 160, 140}, Logo: testLogo(t, 400, 100)}
}

func TestEmailsUseTheCompanyBranding(t *testing.T) {
	origin := "https://app.example.nl"
	token := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	expires := time.Date(2026, 12, 20, 14, 30, 0, 0, time.UTC)
	branding := testBranding(t)
	title := "Wondzorg"
	partly, empty := "Medicatieveiligheid", "  "

	build := map[string]func(branding companyBranding) (mailer.Message, error){
		"verification": func(branding companyBranding) (mailer.Message, error) {
			return emailVerificationEmail(models.EmailVerification{User: testUser(), Origin: &origin, ExpiresAt: expires}, token, branding)
		},
		"password-reset": func(branding companyBranding) (mailer.Message, error) {
			return passwordResetEmail(models.PasswordReset{User: testUser(), Origin: &origin, ExpiresAt: expires}, token, branding)
		},
		"course-reminder": func(branding companyBranding) (mailer.Message, error) {
			return courseReminderEmail(*testUser(), []repositories.ModuleProgress{
				{Title: &title, Completed: 3, Total: 8},
				{Title: &partly, Completed: 0, Total: 1},
				{Title: &empty, Completed: 2, Total: 2},
			}, origin, branding)
		},
		"certificate": func(branding companyBranding) (mailer.Message, error) {
			return certificateEmail(models.ModuleCertificate{UUID: uuid.New(), User: testUser(), Module: &models.Module{Title: &title}}, []byte("%PDF"), branding)
		},
	}

	for name, build := range build {
		t.Run(name, func(t *testing.T) {
			message, err := build(branding)
			if err != nil {
				t.Fatal(err)
			}

			for _, want := range []string{"#c81e5a", "#14a08c", "cid:" + emailLogoContentID, `width="200" height="50"`, `color:#c81e5a;">Zorggroep Noord</td>`, "Beste Sanne"} {
				if !strings.Contains(message.HTML, want) {
					t.Errorf("HTML misses %q", want)
				}
			}
			if strings.Contains(message.HTML, "ZgotmplZ") {
				t.Error("the template rejected a value")
			}
			if !strings.Contains(message.Body, "Beste Sanne,") || strings.Contains(message.Body, "<") {
				t.Errorf("plain text body is wrong:\n%s", message.Body)
			}
			if message.Attachments[0].ContentID != emailLogoContentID {
				t.Error("the logo must be embedded first")
			}

			if dir := os.Getenv("EMAIL_PREVIEW_DIR"); dir != "" {
				writePreview(t, filepath.Join(dir, name+".html"), []byte(strings.ReplaceAll(message.HTML, "cid:"+emailLogoContentID, "logo.png")))
				writePreview(t, filepath.Join(dir, name+".txt"), []byte(message.Body))
				writePreview(t, filepath.Join(dir, "logo.png"), branding.Logo)

				plain, err := build(defaultBranding())
				if err != nil {
					t.Fatal(err)
				}
				writePreview(t, filepath.Join(dir, "default-"+name+".html"), []byte(plain.HTML))
			}
		})
	}
}

// writePreview saves a rendered email, so it can be looked at in a browser.
func writePreview(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write preview: %v", err)
	}
}

func TestTokenEmailsKeepOneCodeInPlainText(t *testing.T) {
	token := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	pattern := regexp.MustCompile(`\b[A-Z2-7]{26}\b`)
	for _, origin := range []*string{nil, new("https://app.example.nl")} {
		message, err := passwordResetEmail(models.PasswordReset{User: testUser(), Origin: origin}, token, defaultBranding())
		if err != nil {
			t.Fatal(err)
		}
		if got := pattern.FindAllString(message.Body, -1); len(got) < 1 || got[0] != token {
			t.Errorf("the code is missing from the plain text:\n%s", message.Body)
		}
		if hasLink := strings.Contains(message.Body, "/reset-password?token="+token); hasLink != (origin != nil) {
			t.Errorf("link shown = %v with origin %v", hasLink, origin)
		}
	}
}

func TestDefaultBrandingHasNoLogoOrCompany(t *testing.T) {
	user := testUser()
	user.Company = nil
	user.NameFirst = nil
	message, err := courseReminderEmail(*user, nil, "", defaultBranding())
	if err != nil {
		t.Fatal(err)
	}
	if len(message.Attachments) != 0 || strings.Contains(message.HTML, "<img") {
		t.Error("no logo to embed")
	}
	if !strings.Contains(message.HTML, defaultCertificateColor.hex()) || !strings.Contains(message.Body, "Beste gebruiker,") {
		t.Error("expected the default color and greeting")
	}
	if strings.Contains(message.Body, "Met vriendelijke groet") {
		t.Error("no sign-off without a company name")
	}
}

func TestButtonTextStaysReadableOnLightColors(t *testing.T) {
	html, _, err := brandedEmail{To: *testUser(), Branding: companyBranding{Primary: rgb{250, 220, 80}, Secondary: rgb{250, 220, 80}},
		Blocks: []emailBlock{button("Ga", "https://example.nl")}}.html()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html, "color:"+darkTextColor.hex()+";text-decoration") {
		t.Error("expected dark text on a light button")
	}
}
