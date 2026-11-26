package dto

import "github.com/go-webauthn/webauthn/protocol"

type BeginPasskeyLoginResponse struct {
	ChallengeToken string                        `json:"challenge_token" doc:"Short-lived token for /login/passkey/finish"`
	Options        *protocol.CredentialAssertion `json:"options" doc:"Options to pass to navigator.credentials.get()"`
}
