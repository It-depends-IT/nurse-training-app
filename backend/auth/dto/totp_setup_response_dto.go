package dto

type TOTPSetupResponse struct {
	Secret string `json:"secret" doc:"Base32 secret, for manual entry in an authenticator app"`
	URL    string `json:"url" doc:"otpauth:// URL, to render as a QR code"`
}
