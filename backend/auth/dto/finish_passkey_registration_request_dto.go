package dto

import "encoding/json"

type FinishPasskeyRegistrationRequest struct {
	ChallengeToken string          `json:"challenge_token" doc:"challenge_token from /passkeys/register/begin"`
	Name           string          `json:"name" minLength:"1" maxLength:"255" doc:"Name to recognise the passkey by, e.g. \"Work laptop\""`
	Credential     json.RawMessage `json:"credential" doc:"The PublicKeyCredential returned by navigator.credentials.create(), serialized with toJSON()"`
}
