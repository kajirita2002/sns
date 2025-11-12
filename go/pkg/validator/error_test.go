package validator

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kajirita2002/sns/go/pkg/pointer"
)

func TestError_Error(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		err      *Error
		expected string
	}{
		{
			name: "error without resource ID",
			err: &Error{
				Resource: ErrorResource{
					Name: "TestResource",
				},
				Field:  "testField",
				Reason: errors.New("test reason"),
			},
			expected: "Resource: TestResource, Field: testField, Reason: test reason",
		},
		{
			name: "error with resource ID",
			err: &Error{
				Resource: ErrorResource{
					Name: "TestResource",
					ID:   pointer.From("123"),
				},
				Field:  "testField",
				Reason: errors.New("test reason"),
			},
			expected: "Resource: TestResource, ResourceID: 123, Field: testField, Reason: test reason",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := tt.err.Error()
			require.Equal(t, tt.expected, got)
		})
	}
}
