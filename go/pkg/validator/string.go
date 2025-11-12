package validator

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

type StringValidator struct {
	optional bool
	value    *string
}

func NewStringValidator(v string) *StringValidator {
	return &StringValidator{value: &v}
}

func NewOptionalStringValidator(v *string) *StringValidator {
	return &StringValidator{value: v, optional: true}
}

func (v *StringValidator) NotEmpty() error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	if *v.value == "" {
		return errors.New("value must not be empty")
	}
	return nil
}

func (v *StringValidator) LenRange(minLength, maxLength int) error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	if utf8.RuneCountInString(*v.value) < minLength {
		return fmt.Errorf("value length must be at least %d runes", minLength)
	}
	if utf8.RuneCountInString(*v.value) > maxLength {
		return fmt.Errorf("value length must be less than or equal to %d runes", maxLength)
	}
	return nil
}

func (v *StringValidator) Max(maxLen int) error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	if utf8.RuneCountInString(*v.value) > maxLen {
		return fmt.Errorf("value length must be less than or equal to %d runes", maxLen)
	}
	return nil
}

func (v *StringValidator) In(vs ...string) error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	for _, s := range vs {
		if *v.value == s {
			return nil
		}
	}
	return fmt.Errorf("value must be one of %v", vs)
}

func (v *StringValidator) NotIn(vs ...string) error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	for _, s := range vs {
		if *v.value == s {
			return fmt.Errorf("value must not be %s", s)
		}
	}
	return nil
}

func (v *StringValidator) IsHTTPURL() error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	u, err := url.Parse(*v.value)
	if err != nil {
		return fmt.Errorf("invalid url: %w", err)
	}
	if u.Scheme == "" {
		return errors.New("the URL scheme is missing")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("the URL scheme must be either http or https: %s", u.Scheme)
	}
	return nil
}

func (v *StringValidator) IsIP() error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	if ip := net.ParseIP(*v.value); ip == nil {
		return errors.New("invalid ip address")
	}
	return nil
}

func (v *StringValidator) IsIPV4() error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	ip := net.ParseIP(*v.value)
	if ip == nil {
		return errors.New("invalid ip address")
	}
	if ip.To4() == nil {
		return errors.New("invalid ipv4 address")
	}
	return nil
}

func (v *StringValidator) IsIPV6() error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	ip := net.ParseIP(*v.value)
	if ip == nil {
		return errors.New("invalid ip address")
	}
	if ip.To4() != nil {
		return errors.New("invalid ipv6 address")
	}
	return nil
}

func (v *StringValidator) IsRFC3339() error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	if _, err := time.Parse(time.RFC3339, *v.value); err != nil {
		return fmt.Errorf("invalid RFC3339 time format: %w", err)
	}
	return nil
}

func (v *StringValidator) IsAWSARN() error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	// TODO: Implement this.
	return nil
}

func (v *StringValidator) HasPrefix(prefix string) error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	if !strings.HasPrefix(*v.value, prefix) {
		return fmt.Errorf("value must have prefix %s", prefix)
	}
	return nil
}

func (v *StringValidator) HasSuffix(suffix string) error {
	if v.value == nil {
		return errors.New("value is not set")
	}
	if !strings.HasSuffix(*v.value, suffix) {
		return fmt.Errorf("value must have suffix %s", suffix)
	}
	return nil
}
