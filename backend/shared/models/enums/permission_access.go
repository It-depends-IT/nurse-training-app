package enums

type PermissionAccess string

const (
	PermissionAccessRead  PermissionAccess = "READ"
	PermissionAccessWrite PermissionAccess = "WRITE"
)

var PermissionAccessEnum = Enum{
	Name: "permission_access",
	Values: []string{
		string(PermissionAccessRead),
		string(PermissionAccessWrite),
	},
}

func (PermissionAccess) EnumValues() []string { return PermissionAccessEnum.Values }

func (a PermissionAccess) Includes(other PermissionAccess) bool {
	switch a {
	case PermissionAccessWrite:
		return other == PermissionAccessWrite || other == PermissionAccessRead
	case PermissionAccessRead:
		return other == PermissionAccessRead
	default:
		return false
	}
}
