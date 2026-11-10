package enums

type CaseType string

const (
	CaseTypeCase CaseType = "CASE"
	CaseTypeTest CaseType = "TEST"
)

var CaseTypeEnum = Enum{
	Name: "case_type",
	Values: []string{
		string(CaseTypeCase),
		string(CaseTypeTest),
	},
}

func (CaseType) EnumValues() []string { return CaseTypeEnum.Values }
