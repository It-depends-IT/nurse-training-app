package enums

type Enum struct {
	Name   string
	Values []string
}

func All() []Enum {
	return []Enum{
		UserStatusEnum,
		CaseTypeEnum,
		CaseStatusEnum,
		QuestionTypeEnum,
		OptionSortTypeEnum,
		RoleTypeEnum,
		PermissionResourceEnum,
		PermissionAccessEnum,
		LoginMethodEnum,
	}
}
