package enums

type ContentStatus string

const (
	ContentStatusPublished ContentStatus = "PUBLISHED"
	ContentStatusConcept   ContentStatus = "CONCEPT"
	ContentStatusArchived  ContentStatus = "ARCHIVED"
)

var ContentStatusEnum = Enum{
	Name: "content_status",
	Values: []string{
		string(ContentStatusPublished),
		string(ContentStatusConcept),
		string(ContentStatusArchived),
	},
}

func (ContentStatus) EnumValues() []string { return ContentStatusEnum.Values }
