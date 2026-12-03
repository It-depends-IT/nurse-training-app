package dto

type RegisterInput struct {
	Origin string `header:"Origin" doc:"Sent by the browser. When it is an allowed frontend origin, the verification email links to its /verify-email page."`
	Body   RegisterRequest
}

type RegisterRequest struct {
	Email     string  `json:"email" format:"email" maxLength:"255"`
	Password  string  `json:"password" minLength:"8" maxLength:"128"`
	NameFirst *string `json:"name_first,omitempty" nullable:"true" maxLength:"255"`
	NameLast  *string `json:"name_last,omitempty" nullable:"true" maxLength:"255"`
}
