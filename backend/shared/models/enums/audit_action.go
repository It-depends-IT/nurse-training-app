package enums

type AuditAction string

const (
	AuditActionCreate         AuditAction = "CREATE"
	AuditActionUpdate         AuditAction = "UPDATE"
	AuditActionDelete         AuditAction = "DELETE"
	AuditActionLogin          AuditAction = "LOGIN"
	AuditActionLoginFailed    AuditAction = "LOGIN_FAILED"
	AuditActionSessionRevoked AuditAction = "SESSION_REVOKED"
	AuditActionAccessDenied   AuditAction = "ACCESS_DENIED"
	AuditActionPrune          AuditAction = "PRUNE"
)

var AuditActionEnum = Enum{
	Name: "audit_action",
	Values: []string{
		string(AuditActionCreate),
		string(AuditActionUpdate),
		string(AuditActionDelete),
		string(AuditActionLogin),
		string(AuditActionLoginFailed),
		string(AuditActionSessionRevoked),
		string(AuditActionAccessDenied),
		string(AuditActionPrune),
	},
}

func (AuditAction) EnumValues() []string { return AuditActionEnum.Values }
