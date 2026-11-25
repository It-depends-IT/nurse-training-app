package models

func All() []any {
	return []any{
		&Company{},
		&CompanyDepartment{},
		&User{},
		&RevokedToken{},
		&Passkey{},
		&UserDepartment{},
		&Asset{},
		&Module{},
		&Theory{},
		&Case{},
		&Term{},
		&Question{},
		&Option{},
		&UserCaseProgress{},
		&ModuleCertificate{},
	}
}
