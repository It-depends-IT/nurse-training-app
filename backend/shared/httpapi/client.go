package httpapi

import (
	"backend/shared/audit"
	"backend/shared/authtoken"
	"context"
	"net"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

type clientKey struct{}

// TrackClient stores the client's IP address and User-Agent in the context of
// every request on the group, so they can be saved with issued tokens and audit logs.
func TrackClient(group *huma.Group) {
	group.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		client := authtoken.Client{
			IPAddress: clientIP(ctx),
			UserAgent: ctx.Header("User-Agent"),
		}
		tracked := audit.WithRequest(ctx.Context(), ctx.Operation().OperationID, client.IPAddress, client.UserAgent)
		next(huma.WithValue(huma.WithContext(ctx, tracked), clientKey{}, client))
	})
}

func CurrentClient(ctx context.Context) authtoken.Client {
	client, _ := ctx.Value(clientKey{}).(authtoken.Client)
	return client
}

func clientIP(ctx huma.Context) string {
	var forwarded string
	ctx.EachHeader(func(name, value string) {
		if strings.EqualFold(name, "X-Forwarded-For") {
			forwarded = value
		}
	})

	if forwarded != "" {
		entries := strings.Split(forwarded, ",")
		if ip := net.ParseIP(strings.TrimSpace(entries[len(entries)-1])); ip != nil {
			return ip.String()
		}
	}

	host, _, err := net.SplitHostPort(ctx.RemoteAddr())
	if err != nil {
		return ctx.RemoteAddr()
	}
	return host
}
