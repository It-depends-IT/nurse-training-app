package enums

type CaseStatus string

const (
	CaseStatusNotStarted CaseStatus = "NOT_STARTED"
	CaseStatusDoing      CaseStatus = "DOING"
	CaseStatusCompleted  CaseStatus = "COMPLETED"
	CaseStatusExtended   CaseStatus = "EXTENDED"
)

var CaseStatusEnum = Enum{
	Name: "case_status",
	Values: []string{
		string(CaseStatusNotStarted),
		string(CaseStatusDoing),
		string(CaseStatusCompleted),
		string(CaseStatusExtended),
	},
}

func (CaseStatus) EnumValues() []string { return CaseStatusEnum.Values }
