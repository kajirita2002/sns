package log

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

// Dummy LogFielder for testing
type dummyFielder struct {
}

func (d dummyFielder) LogFields() []Field {
	return []Field{}
}

func Test_zapField(t *testing.T) {
	t.Parallel()
	time := time.Unix(0, 0)

	tests := []struct {
		name     string
		field    Field
		expected zap.Field
	}{
		{
			name: "String field",
			field: Field{
				key: "key1",
				val: "value1",
				typ: FieldTypeString,
			},
			expected: zap.String("key1", "value1"),
		},
		{
			name: "Int field",
			field: Field{
				key: "count",
				val: 42,
				typ: FieldTypeInt,
			},
			expected: zap.Int("count", 42),
		},
		{
			name: "Bool field",
			field: Field{
				key: "flag",
				val: true,
				typ: FieldTypeBool,
			},
			expected: zap.Bool("flag", true),
		},
		{
			name: "Time field",
			field: Field{
				key: "timestamp",
				val: time,
				typ: FieldTypeTime,
			},
			expected: zap.Time("timestamp", time),
		},
		{
			name: "Error field",
			field: Field{
				key: "error",
				val: errors.New("boom"),
				typ: FieldTypeError,
			},
			expected: zap.NamedError("error", errors.New("boom")),
		},
		{
			name: "Fielder field",
			field: Field{
				key: "object",
				val: dummyFielder{},
				typ: FieldTypeFielder,
			},
			expected: zap.Object("object", zapFielder{fielder: dummyFielder{}}),
		},
		{
			name: "Fielders array",
			field: Field{
				key:         "array",
				typ:         FieldTypeFielders,
				valFielders: []LogFielder{},
			},
			expected: zap.Array("array", zapFielders{fielders: []LogFielder{}}),
		},
		{
			name: "Nil error value",
			field: Field{
				key: "error",
				val: nil,
				typ: FieldTypeError,
			},
			expected: zap.Any("error", nil),
		},
		{
			name: "Any field",
			field: Field{
				key: "any",
				val: nil,
				typ: FieldTypeAny,
			},
			expected: zap.Any("any", nil),
		},
		{
			name: "Errors field",
			field: Field{
				key: "errors",
				val: []error{
					errors.New("error 1"),
					errors.New("error 2"),
				},
				typ: FieldTypeErrors,
			},
			expected: zap.Errors("errors", []error{
				errors.New("error 1"),
				errors.New("error 2"),
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			zf := zapField(tt.field)
			assert.Equal(t, tt.expected, zf, "unexpected zap field type for %s", tt.name)
		})
	}
}
