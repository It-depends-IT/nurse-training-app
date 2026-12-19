package services

import (
	"backend/queue-worker/mailer"
	"backend/shared/models"
	"bytes"
	"fmt"
	"html/template"
	"image"
	_ "image/png"
	"strings"
)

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

var emailTemplate = template.Must(template.New("email").Parse(`<!DOCTYPE html>
<html lang="nl">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Subject}}</title>
</head>
<body style="margin:0;padding:0;background-color:#f3f4f6;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background-color:#f3f4f6;">
<tr><td align="center" style="padding:32px 16px;">
<table role="presentation" width="600" cellpadding="0" cellspacing="0" border="0" style="width:100%;max-width:600px;background-color:#ffffff;border-radius:8px;overflow:hidden;font-family:Inter,'Segoe UI',Helvetica,Arial,sans-serif;color:#1f1f1f;">
<tr>
<td height="6" style="height:6px;line-height:6px;font-size:0;background-color:{{.Primary}};">&nbsp;</td>
</tr>
{{- if .Logo}}
<tr><td style="padding:28px 40px 0 40px;">
<img src="{{.Logo.Src}}" width="{{.Logo.Width}}" height="{{.Logo.Height}}" alt="{{if not .Company}}Logo{{end}}" style="display:block;border:0;outline:none;">
</td></tr>
{{- end}}
{{- if .Company}}
<tr><td style="padding:{{if .Logo}}12px{{else}}28px{{end}} 40px 0 40px;font-size:18px;font-weight:bold;color:{{.Heading}};">{{.Company}}</td></tr>
{{- end}}
<tr><td style="padding:28px 40px 0 40px;">
<h1 style="margin:0;font-size:24px;line-height:32px;font-weight:bold;color:{{.Heading}};">{{.Title}}</h1>
<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="margin-top:12px;"><tr>
<td width="48" height="3" style="width:48px;height:3px;line-height:3px;font-size:0;background-color:{{.Secondary}};">&nbsp;</td>
</tr></table>
</td></tr>
<tr><td style="padding:24px 40px 8px 40px;font-size:16px;line-height:24px;">
<p style="margin:0 0 16px 0;">{{.Greeting}},</p>
{{- range .Blocks}}
{{- if eq .Type "paragraph"}}
<p style="margin:0 0 16px 0;">{{.Text}}</p>
{{- else if eq .Type "button"}}
<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="margin:8px 0 24px 0;"><tr>
<td style="border-radius:6px;background-color:{{$.Primary}};">
<a href="{{.URL}}" style="display:inline-block;padding:12px 24px;font-size:16px;font-weight:bold;color:{{$.ButtonText}};text-decoration:none;border-radius:6px;">{{.Label}}</a>
</td></tr></table>
{{- else if eq .Type "code"}}
<p style="margin:0 0 16px 0;padding:12px 16px;background-color:#f3f4f6;border-radius:6px;font-family:Consolas,Menlo,monospace;font-size:18px;letter-spacing:2px;word-break:break-all;">{{.Text}}</p>
{{- else if eq .Type "progress"}}
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="margin:0 0 16px 0;">
{{- range .Items}}
<tr><td style="padding:8px 0 4px 0;font-size:15px;"><strong>{{.Title}}</strong><span style="color:#6b7280;"> &middot; {{.Label}}</span></td></tr>
<tr><td style="padding:0 0 8px 0;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background-color:#e5e7eb;border-radius:3px;"><tr>
{{- if .Percent}}<td width="{{.Percent}}%" height="6" style="height:6px;line-height:6px;font-size:0;background-color:{{$.Primary}};border-radius:3px;">&nbsp;</td>{{end}}
<td height="6" style="height:6px;line-height:6px;font-size:0;">&nbsp;</td>
</tr></table>
</td></tr>
{{- end}}
</table>
{{- else if eq .Type "detail"}}
<p style="margin:0 0 16px 0;font-size:14px;color:#6b7280;">{{.Label}}<br><span style="color:#1f1f1f;font-family:Consolas,Menlo,monospace;">{{.Text}}</span></p>
{{- else}}
<p style="margin:0 0 16px 0;font-size:14px;line-height:20px;color:#6b7280;">{{.Text}}</p>
{{- end}}
{{- end}}
{{- if .Company}}
<p style="margin:8px 0 16px 0;">Met vriendelijke groet,<br>{{.Company}}</p>
{{- end}}
</td></tr>
<tr><td style="padding:16px 40px 24px 40px;border-top:1px solid #e5e7eb;font-size:12px;line-height:18px;color:#9ca3af;">
Dit is een automatisch verstuurde e-mail.
</td></tr>
</table>
</td></tr>
</table>
</body>
</html>
`))
