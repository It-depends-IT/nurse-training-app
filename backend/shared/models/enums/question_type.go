package enums

type QuestionType string

const (
	QuestionTypeMultipleChoice QuestionType = "MULTIPLE_CHOICE"
	QuestionTypeImage          QuestionType = "IMAGE"
	QuestionTypeTrueFalse      QuestionType = "TRUE_FALSE"
	QuestionTypeMultipleAnswer QuestionType = "MULTIPLE_ANSWER"
)

var QuestionTypeEnum = Enum{
	Name: "question_type",
	Values: []string{
		string(QuestionTypeMultipleChoice),
		string(QuestionTypeImage),
		string(QuestionTypeTrueFalse),
		string(QuestionTypeMultipleAnswer),
	},
}

func (QuestionType) EnumValues() []string { return QuestionTypeEnum.Values }
