package dto

import "github.com/go-webauthn/webauthn/protocol"

type BeginPasskeyRegistrationResponse struct {
	ChallengeToken string                       `json:"challenge_token" doc:"Short-lived token for /passkeys/register/finish"`
	Options        *protocol.CredentialCreation `json:"options" doc:"Options to pass to navigator.credentials.create()"`
}
