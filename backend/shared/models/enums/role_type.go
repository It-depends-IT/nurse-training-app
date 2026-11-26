package enums

// RoleType separates the built-in roles from the roles tenants create
// themselves. A general admin can do everything in every tenant, a tenant admin
// can do everything in their own tenant, and a custom role grants only the
// permissions configured on it.
type RoleType string

const (
	RoleTypeGeneralAdmin RoleType = "GENERAL_ADMIN"
	RoleTypeTenantAdmin  RoleType = "TENANT_ADMIN"
	RoleTypeCustom       RoleType = "CUSTOM"
)

var RoleTypeEnum = Enum{
	Name: "role_type",
	Values: []string{
		string(RoleTypeGeneralAdmin),
		string(RoleTypeTenantAdmin),
		string(RoleTypeCustom),
	},
}

func (RoleType) EnumValues() []string { return RoleTypeEnum.Values }
