package dto

type RegisterRequest struct {
	Email     string  `json:"email" format:"email" maxLength:"255"`
	Password  string  `json:"password" minLength:"8" maxLength:"128"`
	NameFirst *string `json:"name_first,omitempty" nullable:"true" maxLength:"255"`
	NameLast  *string `json:"name_last,omitempty" nullable:"true" maxLength:"255"`
}
