package validator

import (
	"errors"
	"strings"
)

type Error struct {
	Resource   ErrorResource
	Field      string
	Reason     error
	ReasonCode ReasonCode
}

func (e *Error) Error() string {
	var builder strings.Builder
	builder.WriteString("Resource: ")
	builder.WriteString(e.Resource.Name)
	builder.WriteString(",")
	if e.Resource.ID != nil {
		builder.WriteString(" ResourceID: ")
		builder.WriteString(*e.Resource.ID)
		builder.WriteString(",")
	}
	builder.WriteString(" Field: ")
	builder.WriteString(e.Field)
	builder.WriteString(", Reason: ")
	builder.WriteString(e.Reason.Error())
	return builder.String()
}

func NewError(field string, reason error, options ...func(*Error)) *Error {
	e := &Error{
		Field:  field,
		Reason: reason,
	}

	for _, opt := range options {
		opt(e)
	}
	return e
}

func WithResource(resource ErrorResource) func(*Error) {
	return func(e *Error) {
		e.Resource = resource
	}
}

func WithReasonCode(r ReasonCode) func(*Error) {
	return func(e *Error) {
		e.ReasonCode = r
	}
}

type MultiErrors []*Error

func (e MultiErrors) Error() string {
	msgs := make([]string, 0, len(e))
	for _, err := range e {
		msgs = append(msgs, err.Error())
	}

	return strings.Join(msgs, "; ")
}

func (e MultiErrors) Errors() []*Error {
	return e
}

func AsError(err error) (error, bool) { //nolint:revive
	var vErr *Error
	if errors.As(err, &vErr) {
		return vErr, true
	}

	var mvErr MultiErrors
	if errors.As(err, &mvErr) {
		return mvErr, true
	}

	return nil, false
}

func NewValidationError(field string, options ...func(*Error)) *Error {
	return NewError(field, errors.New("validation error"), options...)
}
