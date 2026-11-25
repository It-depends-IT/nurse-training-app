// Package mailer sends email over SMTP.
package mailer

import (
	"backend/shared/config"
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/wneessen/go-mail"
)

type Attachment struct {
	Name        string
	ContentType string
	Data        []byte
}

type Message struct {
	ToName      string
	ToAddress   string
	Subject     string
	Body        string
	Attachments []Attachment
}

type Mailer struct {
	Client *mail.Client
	From   string
}

func New(cfg config.SMTPConfig) (*Mailer, error) {
	opts := []mail.Option{
		mail.WithPort(cfg.Port),
		mail.WithTimeout(30 * time.Second),
	}

	switch cfg.TLS {
	case "tls":
		opts = append(opts, mail.WithSSL())
	case "none":
		opts = append(opts, mail.WithTLSPolicy(mail.NoTLS))
	default:
		opts = append(opts, mail.WithTLSPolicy(mail.TLSMandatory))
	}

	if cfg.Username != "" {
		opts = append(opts,
			mail.WithSMTPAuth(mail.SMTPAuthAutoDiscover),
			mail.WithUsername(cfg.Username),
			mail.WithPassword(cfg.Password),
		)
	}

	client, err := mail.NewClient(cfg.Host, opts...)
	if err != nil {
		return nil, fmt.Errorf("configure smtp client: %w", err)
	}

	return &Mailer{
		Client: client,
		From:   cfg.From,
	}, nil
}

func (m *Mailer) Send(ctx context.Context, message Message) error {
	msg := mail.NewMsg()

	if err := msg.From(m.From); err != nil {
		return fmt.Errorf("invalid sender %q: %w", m.From, err)
	}

	if err := msg.AddToFormat(message.ToName, message.ToAddress); err != nil {
		return fmt.Errorf("invalid recipient %q: %w", message.ToAddress, err)
	}

	msg.Subject(message.Subject)
	msg.SetDate()
	msg.SetMessageID()
	msg.SetBodyString(mail.TypeTextPlain, message.Body)

	for _, attachment := range message.Attachments {
		msg.AttachReadSeeker(attachment.Name, bytes.NewReader(attachment.Data),
			mail.WithFileContentType(mail.ContentType(attachment.ContentType)))
	}

	if err := m.Client.DialAndSendWithContext(ctx, msg); err != nil {
		return fmt.Errorf("send email: %w", err)
	}

	return nil
}
