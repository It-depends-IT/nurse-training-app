package models

func All() []any {
	return []any{
		&Company{},
		&CompanyDepartment{},
		&User{},
		&Token{},
		&PasswordReset{},
		&EmailVerification{},
		&Passkey{},
		&UserDepartment{},
		&Role{},
		&RolePermission{},
		&UserRole{},
		&Asset{},
		&CompanyBranding{},
		&Module{},
		&Theory{},
		&Case{},
		&Term{},
		&Question{},
		&Option{},
		&UserCaseProgress{},
		&ModuleCertificate{},
		&CourseReminderSetting{},
		&CourseReminder{},
		&AuditLog{},
	}
}
