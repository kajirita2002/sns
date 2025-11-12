package validator

import (
	"errors"
	"reflect"
)

type AnyValidator struct {
	value any
}

func NewAnyValidator(v any) *AnyValidator {
	return &AnyValidator{value: v}
}

func (v *AnyValidator) Exist() error {
	if err := v.NotExist(); err != nil {
		return nil //nolint:nilerr
	}
	return errors.New("value must exist")
}

func (v *AnyValidator) NotExist() error {
	if v.value == nil {
		return nil
	}
	switch reflect.TypeOf(v.value).Kind() { //nolint:exhaustive
	case reflect.Ptr, reflect.Map, reflect.Array, reflect.Chan, reflect.Slice:
		if reflect.ValueOf(v.value).IsNil() {
			return nil
		}
	}
	return errors.New("value must not exist")
}
