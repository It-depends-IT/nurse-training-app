package dto

type ForgotPasswordInput struct {
	Origin string `header:"Origin" doc:"Sent by the browser. When it is an allowed frontend origin, the email links to its /reset-password page."`
	Body   ForgotPasswordRequest
}

type ForgotPasswordRequest struct {
	Email string `json:"email" format:"email" maxLength:"255"`
}
