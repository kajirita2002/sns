package validator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNumberValidator_GreaterThan(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		desc             string
		value            int
		target           int
		wantErrorMessage string
	}{
		{
			desc:             "value is greater than target",
			value:            10,
			target:           5,
			wantErrorMessage: "",
		},
		{
			desc:             "value is equal to target",
			value:            5,
			target:           5,
			wantErrorMessage: "value must be greater than 5",
		},
		{
			desc:             "value is less than target",
			value:            5,
			target:           10,
			wantErrorMessage: "value must be greater than 10",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			v := NewNumberValidator(tc.value)
			err := v.GreaterThan(tc.target)
			if tc.wantErrorMessage == "" {
				assert.NoError(t, err)
			} else {
				assert.Equal(t, tc.wantErrorMessage, err.Error())
			}
		})
	}
}

func TestNumberValidator_GreaterThanOrEqual(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		desc             string
		value            int
		target           int
		wantErrorMessage string
	}{
		{
			desc:             "value is greater than target",
			value:            10,
			target:           5,
			wantErrorMessage: "",
		},
		{
			desc:             "value is equal to target",
			value:            5,
			target:           5,
			wantErrorMessage: "",
		},
		{
			desc:             "value is less than target",
			value:            5,
			target:           10,
			wantErrorMessage: "value must be greater than or equal to 10",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			v := NewNumberValidator(tc.value)
			err := v.GreaterThanOrEqual(tc.target)
			if tc.wantErrorMessage == "" {
				assert.NoError(t, err)
			} else {
				assert.Equal(t, tc.wantErrorMessage, err.Error())
			}
		})
	}
}

func TestNumberValidator_LessThan(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		desc             string
		value            int
		target           int
		wantErrorMessage string
	}{
		{
			desc:             "value is greater than target",
			value:            10,
			target:           5,
			wantErrorMessage: "value must be less than 5",
		},
		{
			desc:             "value is equal to target",
			value:            5,
			target:           5,
			wantErrorMessage: "value must be less than 5",
		},
		{
			desc:             "value is less than target",
			value:            5,
			target:           10,
			wantErrorMessage: "",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			v := NewNumberValidator(tc.value)
			err := v.LessThan(tc.target)
			if tc.wantErrorMessage == "" {
				assert.NoError(t, err)
			} else {
				assert.Equal(t, tc.wantErrorMessage, err.Error())
			}
		})
	}
}

func TestNumberValidator_LessThanOrEqual(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		desc             string
		value            int
		target           int
		wantErrorMessage string
	}{
		{
			desc:             "value is greater than target",
			value:            10,
			target:           5,
			wantErrorMessage: "value must be less than or equal to 5",
		},
		{
			desc:             "value is equal to target",
			value:            5,
			target:           5,
			wantErrorMessage: "",
		},
		{
			desc:             "value is less than target",
			value:            5,
			target:           10,
			wantErrorMessage: "",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			v := NewNumberValidator(tc.value)
			err := v.LessThanOrEqual(tc.target)
			if tc.wantErrorMessage == "" {
				assert.NoError(t, err)
			} else {
				assert.Equal(t, tc.wantErrorMessage, err.Error())
			}
		})
	}
}

func TestNumberValidator_Range(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		desc             string
		value            int
		min              int
		max              int
		wantErrorMessage string
	}{
		{
			desc:             "value is greater than max",
			value:            10,
			min:              5,
			max:              8,
			wantErrorMessage: "value must be less than or equal to 8",
		},
		{
			desc:             "value is equal to max",
			value:            8,
			min:              5,
			max:              8,
			wantErrorMessage: "",
		},
		{
			desc:             "value is less than min",
			value:            5,
			min:              6,
			max:              8,
			wantErrorMessage: "value must be greater than or equal to 6",
		},
		{
			desc:             "value is greater than min and less than max",
			value:            7,
			min:              5,
			max:              8,
			wantErrorMessage: "",
		},
		{
			desc:             "value is in middle of min and max",
			value:            6,
			min:              5,
			max:              8,
			wantErrorMessage: "",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			v := NewNumberValidator(tc.value)
			err := v.Range(tc.min, tc.max)
			if tc.wantErrorMessage == "" {
				assert.NoError(t, err)
			} else {
				assert.Equal(t, tc.wantErrorMessage, err.Error())
			}
		})
	}
}

func TestNumberValidator_NotIn(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		desc             string
		value            int
		values           []int
		wantErrorMessage string
	}{
		{
			desc:             "value is not in values",
			value:            10,
			values:           []int{5, 8},
			wantErrorMessage: "",
		},
		{
			desc:             "value is in values",
			value:            5,
			values:           []int{5, 8},
			wantErrorMessage: "value must not be 5",
		},
		{
			desc:             "value is in values",
			value:            8,
			values:           []int{5, 8},
			wantErrorMessage: "value must not be 8",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			v := NewNumberValidator(tc.value)
			err := v.NotIn(tc.values...)
			if tc.wantErrorMessage == "" {
				assert.NoError(t, err)
			} else {
				assert.Equal(t, tc.wantErrorMessage, err.Error())
			}
		})
	}
}
