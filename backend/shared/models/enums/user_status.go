package enums

type UserStatus string

const (
	UserStatusOnboarding         UserStatus = "ONBOARDING"
	UserStatusOnboardingExtended UserStatus = "ONBOARDING_EXTENDED"
	UserStatusActive             UserStatus = "ACTIVE"
	UserStatusInactive           UserStatus = "INACTIVE"
)

var UserStatusEnum = Enum{
	Name: "user_status",
	Values: []string{
		string(UserStatusOnboarding),
		string(UserStatusOnboardingExtended),
		string(UserStatusActive),
		string(UserStatusInactive),
	},
}

func (UserStatus) EnumValues() []string { return UserStatusEnum.Values }
