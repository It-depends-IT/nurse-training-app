package services

import (
	"backend/queue-worker/mailer"
	"backend/shared/models"
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"image"
	_ "image/png"
	"strings"
)

//go:embed templates/email.html
var emailTemplateHTML string

var emailTemplate = template.Must(template.New("email").Parse(emailTemplateHTML))

const (
	emailLogoContentID = "company-logo"
	emailLogoMaxWidth  = 200
	emailLogoMaxHeight = 56
	minButtonContrast  = 4.5
)

type emailBlockKind int

const (
	emailParagraph emailBlockKind = iota
	emailButton
	emailCode
	emailProgress
	emailDetail
	emailNote
)

type emailProgressItem struct {
	Title     string
	Label     string
	Completed int64
	Total     int64
}

func (i emailProgressItem) Percent() int64 {
	if i.Total <= 0 {
		return 0
	}
	return min(100, max(0, i.Completed*100/i.Total))
}

type emailBlock struct {
	Kind  emailBlockKind
	Text  string
	Label string
	URL   string
	Items []emailProgressItem
}

func (b emailBlock) Type() string {
	return [...]string{"paragraph", "button", "code", "progress", "detail", "note"}[b.Kind]
}

func paragraph(text string) emailBlock { return emailBlock{Kind: emailParagraph, Text: text} }
func button(label, url string) emailBlock {
	return emailBlock{Kind: emailButton, Label: label, URL: url}
}
func code(code string) emailBlock { return emailBlock{Kind: emailCode, Text: code} }
func detail(label, value string) emailBlock {
	return emailBlock{Kind: emailDetail, Label: label, Text: value}
}
func note(text string) emailBlock { return emailBlock{Kind: emailNote, Text: text} }
func progress(items []emailProgressItem) emailBlock {
	return emailBlock{Kind: emailProgress, Items: items}
}

type brandedEmail struct {
	To       models.User
	Subject  string
	Title    string
	Greeting string
	Blocks   []emailBlock
	Branding companyBranding
}

func greeting(user models.User, fallback string) string {
	if user.NameFirst != nil {
		return "Beste " + *user.NameFirst
	}
	return fallback
}

func companyName(user models.User) string {
	if user.Company == nil || user.Company.Name == nil {
		return ""
	}
	return strings.TrimSpace(*user.Company.Name)
}

func (e brandedEmail) message() (mailer.Message, error) {
	html, logo, err := e.html()
	if err != nil {
		return mailer.Message{}, err
	}

	message := mailer.Message{
		ToName:    recipientName(e.To),
		ToAddress: e.To.Email,
		Subject:   e.Subject,
		Body:      e.text(),
		HTML:      html,
	}
	if logo {
		message.Attachments = append(message.Attachments, mailer.Attachment{
			Name:        "logo.png",
			ContentType: "image/png",
			Data:        e.Branding.Logo,
			ContentID:   emailLogoContentID,
		})
	}
	return message, nil
}

func (e brandedEmail) text() string {
	parts := []string{e.Greeting + ","}
	for _, block := range e.Blocks {
		switch block.Kind {
		case emailButton:
			parts = append(parts, block.URL)
		case emailDetail:
			parts = append(parts, block.Label+": "+block.Text)
		case emailProgress:
			lines := make([]string, len(block.Items))
			for i, item := range block.Items {
				lines[i] = fmt.Sprintf("- %s: %s", item.Title, item.Label)
			}
			parts = append(parts, strings.Join(lines, "\n"))
		default:
			parts = append(parts, block.Text)
		}
	}
	if name := companyName(e.To); name != "" {
		parts = append(parts, "Met vriendelijke groet,\n"+name)
	}
	return strings.Join(parts, "\n\n")
}

type emailView struct {
	brandedEmail
	Company    string
	Primary    string
	Secondary  string
	Heading    string
	ButtonText string
	Logo       *emailLogo
}

type emailLogo struct {
	Src           template.URL
	Width, Height int
}

func (e brandedEmail) html() (string, bool, error) {
	b := e.Branding
	buttonText := "#ffffff"
	if contrastWithWhite(b.Primary) < minButtonContrast {
		buttonText = darkTextColor.hex()
	}

	view := emailView{
		brandedEmail: e,
		Company:      companyName(e.To),
		Primary:      b.Primary.hex(),
		Secondary:    b.Secondary.hex(),
		Heading:      b.titleColor().hex(),
		ButtonText:   buttonText,
		Logo:         logoSize(b.Logo),
	}

	var buf bytes.Buffer
	if err := emailTemplate.Execute(&buf, view); err != nil {
		return "", false, fmt.Errorf("render email: %w", err)
	}
	return buf.String(), view.Logo != nil, nil
}

func logoSize(logo []byte) *emailLogo {
	if logo == nil {
		return nil
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(logo))
	if err != nil || config.Width <= 0 || config.Height <= 0 {
		return nil
	}
	scale := min(1, float64(emailLogoMaxWidth)/float64(config.Width), float64(emailLogoMaxHeight)/float64(config.Height))
	return &emailLogo{
		Src:    "cid:" + emailLogoContentID,
		Width:  max(1, int(float64(config.Width)*scale)),
		Height: max(1, int(float64(config.Height)*scale)),
	}
}

func (c rgb) hex() string {
	return fmt.Sprintf("#%02x%02x%02x", c.r, c.g, c.b)
}
