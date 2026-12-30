package enums

type PermissionResource string

const (
	PermissionResourceUsers            PermissionResource = "USERS"
	PermissionResourceDepartments      PermissionResource = "DEPARTMENTS"
	PermissionResourceUserDepartments  PermissionResource = "USER_DEPARTMENTS"
	PermissionResourceModules          PermissionResource = "MODULES"
	PermissionResourceTheories         PermissionResource = "THEORIES"
	PermissionResourceCases            PermissionResource = "CASES"
	PermissionResourceTerms            PermissionResource = "TERMS"
	PermissionResourceQuestions        PermissionResource = "QUESTIONS"
	PermissionResourceOptions          PermissionResource = "OPTIONS"
	PermissionResourceUserCaseProgress PermissionResource = "USER_CASE_PROGRESS"
	PermissionResourceRoles            PermissionResource = "ROLES"
	PermissionResourceAssets           PermissionResource = "ASSETS"
	PermissionResourceCompanyBranding  PermissionResource = "COMPANY_BRANDING"
	PermissionResourceCourseReminders  PermissionResource = "COURSE_REMINDERS"
	PermissionResourceAuditLogs        PermissionResource = "AUDIT_LOGS"
)

var PermissionResourceEnum = Enum{
	Name: "permission_resource",
	Values: []string{
		string(PermissionResourceUsers),
		string(PermissionResourceDepartments),
		string(PermissionResourceUserDepartments),
		string(PermissionResourceModules),
		string(PermissionResourceTheories),
		string(PermissionResourceCases),
		string(PermissionResourceTerms),
		string(PermissionResourceQuestions),
		string(PermissionResourceOptions),
		string(PermissionResourceUserCaseProgress),
		string(PermissionResourceRoles),
		string(PermissionResourceAssets),
		string(PermissionResourceCompanyBranding),
		string(PermissionResourceCourseReminders),
		string(PermissionResourceAuditLogs),
	},
}

func (PermissionResource) EnumValues() []string { return PermissionResourceEnum.Values }
