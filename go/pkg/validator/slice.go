package validator

import (
	"errors"
	"fmt"
)

type SliceValidator[T comparable] struct {
	value []T
}

func NewSliceValidator[T comparable](v []T) *SliceValidator[T] {
	return &SliceValidator[T]{value: v}
}

func (v *SliceValidator[T]) NotEmpty() error {
	if len(v.value) == 0 {
		return errors.New("list must not be empty")
	}
	return nil
}

func (v *SliceValidator[T]) LenEqual(n int) error {
	if len(v.value) != n {
		return fmt.Errorf("list must have %v elements", n)
	}
	return nil
}

func (v *SliceValidator[T]) LenGreaterThan(n int) error {
	if len(v.value) <= n {
		return fmt.Errorf("list must have more than %v elements", n)
	}
	return nil
}

func (v *SliceValidator[T]) LenGreaterThanOrEqual(n int) error {
	if len(v.value) < n {
		return fmt.Errorf("list must have at least %v elements", n)
	}
	return nil
}

func (v *SliceValidator[T]) LenLessThan(n int) error {
	if len(v.value) >= n {
		return fmt.Errorf("list must have fewer than %v elements", n)
	}
	return nil
}

func (v *SliceValidator[T]) LenLessThanOrEqual(n int) error {
	if len(v.value) > n {
		return fmt.Errorf("list must have at most %v elements", n)
	}
	return nil
}

func (v *SliceValidator[T]) LenRange(minLen, maxLen int) error {
	if len(v.value) < minLen {
		return fmt.Errorf("list must have at least %v elements", minLen)
	}
	if len(v.value) > maxLen {
		return fmt.Errorf("list must have at most %v elements", maxLen)
	}
	return nil
}

func (v *SliceValidator[T]) Contains(e T) error {
	for _, elem := range v.value {
		if elem == e {
			return nil
		}
	}
	return fmt.Errorf("list must contain %v", e)
}

func (v *SliceValidator[T]) NotContains(e T) error {
	for _, elem := range v.value {
		if elem == e {
			return fmt.Errorf("list must not contain %v", e)
		}
	}
	return nil
}

func (v *SliceValidator[T]) Unique() error {
	seen := make(map[T]struct{}, len(v.value))
	for _, elem := range v.value {
		if _, ok := seen[elem]; ok {
			return errors.New("list must not have duplicate elements")
		}
		seen[elem] = struct{}{}
	}
	return nil
}

func (v *SliceValidator[T]) ElementIn(es ...T) error {
	m := make(map[T]struct{}, len(es))
	for _, e := range es {
		m[e] = struct{}{}
	}
	for _, elem := range v.value {
		if _, ok := m[elem]; !ok {
			return fmt.Errorf("element %v is not allowed", elem)
		}
	}
	return nil
}
