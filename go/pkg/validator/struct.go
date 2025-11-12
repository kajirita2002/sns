package validator

import (
	extvalidator "github.com/go-playground/validator/v10"
)

// We use a shared validator instance to get better performance
// by utilizing the cache of struct information.
//
//nolint:gochecknoglobals
var structValidator *extvalidator.Validate

//nolint:gochecknoinits
func init() {
	// TODO: switch to initialize using the WithRequiredStructEnabled option
	// which is opt-in to new behaviour that will become the default behaviour in v11+.
	structValidator = extvalidator.New() // extvalidator.WithRequiredStructEnabled())
}

// ValidateTaggedStruct validates the struct that has tags defined as github.com/go-playground/validator/v10.
func ValidateTaggedStruct(v interface{}) error {
	// TODO: Wrap to our error type.
	return structValidator.Struct(v)
}
