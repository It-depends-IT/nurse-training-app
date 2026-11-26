package dto

import "encoding/json"

type FinishPasskeyLoginRequest struct {
	ChallengeToken string          `json:"challenge_token" doc:"challenge_token from /login/passkey/begin"`
	Credential     json.RawMessage `json:"credential" doc:"The PublicKeyCredential returned by navigator.credentials.get(), serialized with toJSON()"`
}
