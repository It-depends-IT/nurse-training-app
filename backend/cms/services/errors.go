package services

import "errors"

var (
	ErrAssetCompanyChange           = errors.New("assets can't move to another company")
	ErrDomainTaken                  = errors.New("a company with this domain already exists")
	ErrStartQuestionNotInCase       = errors.New("the start question must be a question of this case")
	ErrNextQuestionNotInCase        = errors.New("the next question must be a question of the same case")
	ErrCurrentQuestionNotInCase     = errors.New("the current question must be a question of the case")
	ErrDuplicateUUID                = errors.New("a uuid can only be used for one question, option or term")
	ErrBrandingCompanyChange        = errors.New("company branding can't move to another company")
	ErrLogoNotInCompany             = errors.New("the logo must be an asset of the same company")
	ErrReminderSettingCompanyChange = errors.New("course reminder settings can't move to another company")
	ErrDepartmentNotInUserCompany   = errors.New("the department must belong to the user's company")
)
