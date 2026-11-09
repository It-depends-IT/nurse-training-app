package models

func All() []any {
	return []any{
		&Company{},
		&CompanyDepartment{},
		&User{},
		&UserDepartment{},
		&Asset{},
		&Module{},
		&Theory{},
		&Case{},
		&Term{},
		&Question{},
		&Option{},
		&UserCaseProgress{},
	}
}
