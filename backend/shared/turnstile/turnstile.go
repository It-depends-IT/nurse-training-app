package turnstile

import (
	"backend/shared/resilience"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
)

const (
	siteverifyURL  = "https://challenges.cloudflare.com/turnstile/v0/siteverify"
	maxTokenLength = 2048
)

var ErrInvalidToken = errors.New("invalid turnstile token")

var invalidTokenCodes = []string{"missing-input-response", "invalid-input-response", "timeout-or-duplicate"}

var siteverifyPolicy = resilience.Options{
	Timeout:          5 * time.Second,
	MaxRetries:       2,
	Backoff:          250 * time.Millisecond,
	MaxBackoff:       time.Second,
	FailureThreshold: 5,
	OpenDelay:        30 * time.Second,
	IsFailure:        func(err error) bool { return !errors.Is(err, ErrInvalidToken) },
}

type Verifier struct {
	Client    *http.Client
	SecretKey string
	logger    *slog.Logger
	guard     *resilience.Guard
}

func NewVerifier(secretKey string, logger *slog.Logger) (*Verifier, error) {
	if secretKey == "" {
		return nil, errors.New("TURNSTILE_SECRET_KEY is not set")
	}

	return &Verifier{
		Client:    &http.Client{},
		SecretKey: secretKey,
		logger:    logger.With("dependency", "turnstile"),
		guard:     resilience.NewGuard("turnstile", logger, siteverifyPolicy),
	}, nil
}

type siteverifyRequest struct {
	Secret         string `json:"secret"`
	Response       string `json:"response"`
	RemoteIP       string `json:"remoteip,omitempty"`
	IdempotencyKey string `json:"idempotency_key"`
}

type siteverifyResponse struct {
	Success    bool     `json:"success"`
	ErrorCodes []string `json:"error-codes"`
}

func (v *Verifier) Verify(ctx context.Context, token, remoteIP string) error {
	if token == "" || len(token) > maxTokenLength {
		return ErrInvalidToken
	}

	req := siteverifyRequest{
		Secret:         v.SecretKey,
		Response:       token,
		RemoteIP:       remoteIP,
		IdempotencyKey: uuid.NewString(),
	}

	err := v.guard.Run(ctx, func(ctx context.Context) error {
		return v.verify(ctx, req)
	})
	switch {
	case err == nil, errors.Is(err, ErrInvalidToken):
		return err
	case errors.Is(err, resilience.ErrUnavailable):
		return err
	}

	v.logger.Error("failed to verify turnstile token", "error", err)
	return fmt.Errorf("%w: %w", resilience.ErrUnavailable, err)
}

func (v *Verifier) verify(ctx context.Context, req siteverifyRequest) error {
	body, err := json.Marshal(req)
	if err != nil {
		return err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, siteverifyURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	res, err := v.Client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("siteverify: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("siteverify: unexpected status %d", res.StatusCode)
	}

	var result siteverifyResponse
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return fmt.Errorf("siteverify: decode response: %w", err)
	}

	if result.Success {
		return nil
	}
	if slices.ContainsFunc(result.ErrorCodes, func(code string) bool { return slices.Contains(invalidTokenCodes, code) }) {
		return ErrInvalidToken
	}
	return fmt.Errorf("siteverify: %v", result.ErrorCodes)
}
