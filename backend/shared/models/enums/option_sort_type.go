package enums

type OptionSortType string

const (
	OptionSortTypeIndex  OptionSortType = "INDEX"
	OptionSortTypeRandom OptionSortType = "RANDOM"
)

var OptionSortTypeEnum = Enum{
	Name: "option_sort_type",
	Values: []string{
		string(OptionSortTypeIndex),
		string(OptionSortTypeRandom),
	},
}

func (OptionSortType) EnumValues() []string { return OptionSortTypeEnum.Values }
