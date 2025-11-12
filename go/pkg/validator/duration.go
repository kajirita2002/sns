package validator

import (
	"errors"
	"fmt"
	"time"
)

type DurationValidator struct {
	optional bool
	value    *time.Duration
}

func NewDurationValidator(v time.Duration) *DurationValidator {
	return &DurationValidator{value: &v}
}

func NewOptionalDurationValidator(v *time.Duration) *DurationValidator {
	return &DurationValidator{value: v, optional: true}
}

func (v *DurationValidator) GreaterThan(minValue int) error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	s := int(v.value.Seconds())
	if s <= minValue {
		return fmt.Errorf("value must be greater than %d seconds", minValue)
	}
	return nil
}

func (v *DurationValidator) RangeInSeconds(minValue int, maxValue int) error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	s := int(v.value.Seconds())
	if s < minValue {
		return fmt.Errorf("value must be greater than or equal to %d seconds", minValue)
	}
	if s > maxValue {
		return fmt.Errorf("value must be less than or equal to %d seconds", maxValue)
	}
	return nil
}
