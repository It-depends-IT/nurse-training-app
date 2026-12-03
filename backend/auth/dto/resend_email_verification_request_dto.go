package dto

type ResendEmailVerificationInput struct {
	Origin string `header:"Origin" doc:"Sent by the browser. When it is an allowed frontend origin, the email links to its /verify-email page."`
	Body   ResendEmailVerificationRequest
}

type ResendEmailVerificationRequest struct {
	Email string `json:"email" format:"email" maxLength:"255"`
}
