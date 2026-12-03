package httpapi

import (
	"backend/shared/resilience"
	"backend/shared/turnstile"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

const TurnstileHeader = "X-Turnstile-Token"

func RequireTurnstile(group *huma.Group, verifier *turnstile.Verifier) {
	group.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		err := verifier.Verify(ctx.Context(), ctx.Header(TurnstileHeader), clientIP(ctx))
		switch {
		case err == nil:
			next(ctx)
		case errors.Is(err, turnstile.ErrInvalidToken):
			_ = huma.WriteErr(group, ctx, http.StatusBadRequest, "invalid turnstile token")
		case errors.Is(err, resilience.ErrUnavailable), errors.Is(err, resilience.ErrTimeout):
			_ = huma.WriteErr(group, ctx, http.StatusServiceUnavailable, "turnstile verification unavailable")
		default:
			_ = huma.WriteErr(group, ctx, http.StatusInternalServerError, "internal server error")
		}
	})
	group.UseSimpleModifier(func(op *huma.Operation) {
		op.Parameters = append(op.Parameters, &huma.Param{
			Name:        TurnstileHeader,
			In:          "header",
			Description: "A Cloudflare Turnstile token. Every token can be used once.",
			Required:    true,
			Schema:      &huma.Schema{Type: huma.TypeString},
		})
		op.Errors = append(op.Errors, http.StatusBadRequest, http.StatusServiceUnavailable)
	})
}
