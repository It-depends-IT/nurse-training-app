package models

func All() []any {
	return []any{
		&Company{},
		&CompanyDepartment{},
		&User{},
		&Token{},
		&PasswordReset{},
		&Passkey{},
		&UserDepartment{},
		&Role{},
		&RolePermission{},
		&UserRole{},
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
