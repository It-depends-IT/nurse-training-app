package enums

type LoginMethod string

const (
	LoginMethodPassword LoginMethod = "PASSWORD"
	LoginMethodPasskey  LoginMethod = "PASSKEY"
)

var LoginMethodEnum = Enum{
	Name: "login_method",
	Values: []string{
		string(LoginMethodPassword),
		string(LoginMethodPasskey),
	},
}

func (LoginMethod) EnumValues() []string { return LoginMethodEnum.Values }
