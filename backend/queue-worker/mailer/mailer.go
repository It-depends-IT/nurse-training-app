package mailer

import (
	"backend/shared/config"
	"backend/shared/resilience"
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/wneessen/go-mail"
)

var ErrPermanent = errors.New("permanent mail failure")

var smtpPolicy = resilience.Options{
	Timeout:          45 * time.Second,
	MaxRetries:       2,
	Backoff:          2 * time.Second,
	MaxBackoff:       10 * time.Second,
	FailureThreshold: 3,
	OpenDelay:        time.Minute,
	IsFailure:        func(err error) bool { return !errors.Is(err, ErrPermanent) },
}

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
	guard  *resilience.Guard
}

func New(cfg config.SMTPConfig, logger *slog.Logger) (*Mailer, error) {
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
		guard:  resilience.NewGuard("smtp", logger, smtpPolicy),
	}, nil
}

func (m *Mailer) Send(ctx context.Context, message Message) error {
	msg := mail.NewMsg()

	if err := msg.From(m.From); err != nil {
		return fmt.Errorf("%w: invalid sender %q: %w", ErrPermanent, m.From, err)
	}

	if err := msg.AddToFormat(message.ToName, message.ToAddress); err != nil {
		return fmt.Errorf("%w: invalid recipient %q: %w", ErrPermanent, message.ToAddress, err)
	}

	msg.Subject(message.Subject)
	msg.SetDate()
	msg.SetMessageID()
	msg.SetBodyString(mail.TypeTextPlain, message.Body)

	for _, attachment := range message.Attachments {
		msg.AttachReadSeeker(attachment.Name, bytes.NewReader(attachment.Data),
			mail.WithFileContentType(mail.ContentType(attachment.ContentType)))
	}

	return m.guard.Run(ctx, func(ctx context.Context) error {
		if err := m.Client.DialAndSendWithContext(ctx, msg); err != nil {
			return fmt.Errorf("send email: %w", classify(err))
		}
		return nil
	})
}

func (m *Mailer) Available() bool {
	return m.guard.Available()
}

func (m *Mailer) WaitUntilAvailable(ctx context.Context) error {
	return m.guard.WaitUntilAvailable(ctx)
}

func classify(err error) error {
	var sendErr *mail.SendError
	if errors.As(err, &sendErr) && sendErr.ErrorCode() >= 500 && sendErr.ErrorCode() < 600 {
		return fmt.Errorf("%w: %w", ErrPermanent, err)
	}
	return err
}
