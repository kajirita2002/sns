package validator

import (
	"errors"
	"fmt"
)

type Number interface {
	int | int32 | int64 | float32 | float64 | uint | uint32 | uint64
}

type NumberValidator[T Number] struct {
	optional bool
	value    *T
}

func NewNumberValidator[T Number](v T) *NumberValidator[T] {
	return &NumberValidator[T]{value: &v}
}

func NewOptionalNumberValidator[T Number](v *T) *NumberValidator[T] {
	return &NumberValidator[T]{value: v, optional: true}
}

func (v *NumberValidator[T]) GreaterThan(n T) error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	if *v.value <= n {
		return fmt.Errorf("value must be greater than %v", n)
	}
	return nil
}

func (v *NumberValidator[T]) GreaterThanOrEqual(n T) error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	if *v.value < n {
		return fmt.Errorf("value must be greater than or equal to %v", n)
	}
	return nil
}

func (v *NumberValidator[T]) LessThan(n T) error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	if *v.value >= n {
		return fmt.Errorf("value must be less than %v", n)
	}
	return nil
}

func (v *NumberValidator[T]) LessThanOrEqual(n T) error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	if *v.value > n {
		return fmt.Errorf("value must be less than or equal to %v", n)
	}
	return nil
}

func (v *NumberValidator[T]) Range(minValue, maxValue T) error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	if *v.value < minValue {
		return fmt.Errorf("value must be greater than or equal to %v", minValue)
	}
	if *v.value > maxValue {
		return fmt.Errorf("value must be less than or equal to %v", maxValue)
	}
	return nil
}

func (v *NumberValidator[T]) In(ns ...T) error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	for _, n := range ns {
		if *v.value == n {
			return nil
		}
	}
	return fmt.Errorf("value must be one of %v", ns)
}

func (v *NumberValidator[T]) NotIn(ns ...T) error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	for _, n := range ns {
		if *v.value == n {
			return fmt.Errorf("value must not be %v", n)
		}
	}
	return nil
}
