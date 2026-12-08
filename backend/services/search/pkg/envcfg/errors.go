package envcfg

import "errors"

var (
	errRequiredEnvNotSet = errors.New("required environment variable is not set")
	errEmptyString       = errors.New("string value must not be empty")
	errEmptyRequiredList = errors.New("required list must contain at least one item")
	errNilConversionFunc = errors.New("conversion function must not be nil")
	errNilValidationRule = errors.New("validation rule must not be nil")
)
