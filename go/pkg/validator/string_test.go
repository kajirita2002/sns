package validator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStringValidator_NotEmpty(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		desc             string
		value            string
		wantErrorMessage string
	}{
		{
			desc:             "value is not empty",
			value:            "hello",
			wantErrorMessage: "",
		},
		{
			desc:             "value is empty",
			value:            "",
			wantErrorMessage: "value must not be empty",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			v := NewStringValidator(tc.value)
			err := v.NotEmpty()
			if tc.wantErrorMessage == "" {
				assert.NoError(t, err)
			} else {
				assert.Equal(t, tc.wantErrorMessage, err.Error())
			}
		})
	}
}

func TestStringValidator_LenRange(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		desc             string
		value            string
		min              int
		max              int
		wantErrorMessage string
	}{
		{
			desc:             "value length is in range",
			value:            "hello",
			min:              1,
			max:              5,
			wantErrorMessage: "",
		},
		{
			desc:             "value length is less than min",
			value:            "hello",
			min:              6,
			max:              10,
			wantErrorMessage: "value length must be at least 6 runes",
		},
		{
			desc:             "value length is greater than max",
			value:            "hello",
			min:              1,
			max:              4,
			wantErrorMessage: "value length must be less than or equal to 4 runes",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			v := NewStringValidator(tc.value)
			err := v.LenRange(tc.min, tc.max)
			if tc.wantErrorMessage == "" {
				assert.NoError(t, err)
			} else {
				assert.Equal(t, tc.wantErrorMessage, err.Error())
			}
		})
	}
}

func TestStringValidator_In(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		desc             string
		value            string
		validValues      []string
		wantErrorMessage string
	}{
		{
			desc:             "value is in valid values",
			value:            "hello",
			validValues:      []string{"hello", "world"},
			wantErrorMessage: "",
		},
		{
			desc:             "value is not in valid values",
			value:            "hello",
			validValues:      []string{"world", "foo"},
			wantErrorMessage: "value must be one of [world foo]",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			v := NewStringValidator(tc.value)
			err := v.In(tc.validValues...)
			if tc.wantErrorMessage == "" {
				assert.NoError(t, err)
			} else {
				assert.Equal(t, tc.wantErrorMessage, err.Error())
			}
		})
	}
}

func TestStringValidator_NotIn(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		desc             string
		value            string
		invalidValues    []string
		wantErrorMessage string
	}{
		{
			desc:             "value is not in invalid values",
			value:            "hello",
			invalidValues:    []string{"world", "foo"},
			wantErrorMessage: "",
		},
		{
			desc:             "value is in invalid values",
			value:            "hello",
			invalidValues:    []string{"hello", "world"},
			wantErrorMessage: "value must not be hello",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			v := NewStringValidator(tc.value)
			err := v.NotIn(tc.invalidValues...)
			if tc.wantErrorMessage == "" {
				assert.NoError(t, err)
			} else {
				assert.Equal(t, tc.wantErrorMessage, err.Error())
			}
		})
	}
}

func TestStringValidator_IsHTTPURL(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		desc             string
		value            string
		wantErrorMessage string
	}{
		{
			desc:             "value is a valid http url",
			value:            "http://example.com",
			wantErrorMessage: "",
		},
		{
			desc:             "value is a valid https url",
			value:            "https://example.com",
			wantErrorMessage: "",
		},
		{
			desc:             "value is not a valid url",
			value:            "example.com",
			wantErrorMessage: "the URL scheme is missing",
		},
		{
			desc:             "value is not a valid http url",
			value:            "ftp://example.com",
			wantErrorMessage: "the URL scheme must be either http or https: ftp",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			v := NewStringValidator(tc.value)
			err := v.IsHTTPURL()
			if tc.wantErrorMessage == "" {
				assert.NoError(t, err)
			} else {
				assert.Equal(t, tc.wantErrorMessage, err.Error())
			}
		})
	}
}

func TestStringValidator_IsIP(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		desc             string
		value            string
		wantErrorMessage string
	}{
		{
			desc:             "value is a valid ipv4 address",
			value:            "192.168.1.1",
			wantErrorMessage: "",
		},
		{
			desc:             "value is a valid ipv6 address",
			value:            "2001:0db8:85a3:0000:0000:8a2e:0370:7334",
			wantErrorMessage: "",
		},
		{
			desc:             "value is not a valid ip address",
			value:            "example.com",
			wantErrorMessage: "invalid ip address",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			v := NewStringValidator(tc.value)
			err := v.IsIP()
			if tc.wantErrorMessage == "" {
				assert.NoError(t, err)
			} else {
				assert.Equal(t, tc.wantErrorMessage, err.Error())
			}
		})
	}
}

func TestStringValidator_IsIPV4(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		desc             string
		value            string
		wantErrorMessage string
	}{
		{
			desc:             "value is a valid ipv4 address",
			value:            "192.168.1.1",
			wantErrorMessage: "",
		},
		{
			desc:             "invalid ipv4 address for ipv6",
			value:            "2001:0db8:85a3:0000:0000:8a2e:0370:7334",
			wantErrorMessage: "invalid ipv4 address",
		},
		{
			desc:             "value is not a valid ip address",
			value:            "example.com",
			wantErrorMessage: "invalid ip address",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			v := NewStringValidator(tc.value)
			err := v.IsIPV4()
			if tc.wantErrorMessage == "" {
				assert.NoError(t, err)
			} else {
				assert.Equal(t, tc.wantErrorMessage, err.Error())
			}
		})
	}
}

func TestStringValidator_IsIPV6(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		desc             string
		value            string
		wantErrorMessage string
	}{
		{
			desc:             "value is a valid ipv6 address",
			value:            "2001:0db8:85a3:0000:0000:8a2e:0370:7334",
			wantErrorMessage: "",
		},
		{
			desc:             "invalid ipv6 address for ipv4",
			value:            "127.0.0.1",
			wantErrorMessage: "invalid ipv6 address",
		},
		{
			desc:             "value is not a valid ip address",
			value:            "example.com",
			wantErrorMessage: "invalid ip address",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			v := NewStringValidator(tc.value)
			err := v.IsIPV6()
			if tc.wantErrorMessage == "" {
				assert.NoError(t, err)
			} else {
				assert.Equal(t, tc.wantErrorMessage, err.Error())
			}
		})
	}
}

func TestStringValidator_IsRFC3339(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		desc             string
		value            string
		wantErrorMessage string
	}{
		{
			desc:             "value is a valid RFC3339 time",
			value:            "2021-07-01T00:00:00Z",
			wantErrorMessage: "",
		},
		{
			desc:             "value is not a valid RFC3339 time",
			value:            "hello",
			wantErrorMessage: `invalid RFC3339 time format: parsing time "hello" as "2006-01-02T15:04:05Z07:00": cannot parse "hello" as "2006"`,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			v := NewStringValidator(tc.value)
			err := v.IsRFC3339()
			if tc.wantErrorMessage == "" {
				assert.NoError(t, err)
			} else {
				assert.Equal(t, tc.wantErrorMessage, err.Error())
			}
		})
	}
}
