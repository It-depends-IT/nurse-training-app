package models

func All() []any {
	return []any{
		&Company{},
		&CompanyDepartment{},
		&User{},
		&RevokedToken{},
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
