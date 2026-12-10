package services

import "errors"

var (
	ErrAssetCompanyChange    = errors.New("assets can't move to another company")
	ErrBrandingCompanyChange = errors.New("company branding can't move to another company")
	ErrLogoNotInCompany      = errors.New("the logo must be an asset of the same company")
)
