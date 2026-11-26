package enums

type RoleType string

const (
	RoleTypeGeneralAdmin RoleType = "GENERAL_ADMIN"
	RoleTypeCompanyAdmin RoleType = "COMPANY_ADMIN"
	RoleTypeCustom       RoleType = "CUSTOM"
)

var RoleTypeEnum = Enum{
	Name: "role_type",
	Values: []string{
		string(RoleTypeGeneralAdmin),
		string(RoleTypeCompanyAdmin),
		string(RoleTypeCustom),
	},
}

func (RoleType) EnumValues() []string { return RoleTypeEnum.Values }
