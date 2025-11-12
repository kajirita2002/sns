package log

import (
	"time"
)

type FieldType uint8

const (
	FieldTypeUnknown FieldType = iota
	FieldTypeString
	FieldTypeStrings
	FieldTypeInt
	FieldTypeInt32
	FieldTypeInt32s
	FieldTypeInt64
	FieldTypeInt64s
	FieldTypeFloat32
	FieldTypeFloat32s
	FieldTypeFloat64
	FieldTypeFloat64s
	FieldTypeUint
	FieldTypeUint8
	FieldTypeUint16
	FieldTypeUint32
	FieldTypeUint64
	FieldTypeBool
	FieldTypeTime
	FieldTypeDuration
	FieldTypeError
	FieldTypeErrors
	FieldTypeFielder
	FieldTypeFielders
	FieldTypeAny
)

type Field struct {
	key         string
	val         any
	valFielders []LogFielder
	typ         FieldType
}

func String(key, value string) Field {
	return Field{key: key, val: value, typ: FieldTypeString}
}

func StringP(key string, value *string) Field {
	if value == nil {
		return Field{key: key, val: "nil", typ: FieldTypeString}
	}
	return Field{key: key, val: *value, typ: FieldTypeString}
}

func Strings(key string, value []string) Field {
	return Field{key: key, val: value, typ: FieldTypeStrings}
}

func Int(key string, value int) Field {
	return Field{key: key, val: value, typ: FieldTypeInt}
}

func IntP(key string, value *int) Field {
	if value == nil {
		return Field{key: key, val: "nil", typ: FieldTypeString}
	}
	return Field{key: key, val: *value, typ: FieldTypeInt}
}

func Int32(key string, value int32) Field {
	return Field{key: key, val: value, typ: FieldTypeInt32}
}

func Int32P(key string, value *int32) Field {
	if value == nil {
		return Field{key: key, val: "nil", typ: FieldTypeString}
	}
	return Field{key: key, val: *value, typ: FieldTypeInt32}
}

func Int32s(key string, values []int32) Field {
	return Field{key: key, val: values, typ: FieldTypeInt32s}
}

func Int64(key string, value int64) Field {
	return Field{key: key, val: value, typ: FieldTypeInt64}
}

func Int64P(key string, value *int64) Field {
	if value == nil {
		return Field{key: key, val: "nil", typ: FieldTypeString}
	}
	return Field{key: key, val: *value, typ: FieldTypeInt64}
}

func Int64s(key string, values []int64) Field {
	return Field{key: key, val: values, typ: FieldTypeInt64s}
}

func Float32(key string, value float32) Field {
	return Field{key: key, val: value, typ: FieldTypeFloat32}
}

func Float32P(key string, value *float32) Field {
	if value == nil {
		return Field{key: key, val: "nil", typ: FieldTypeString}
	}
	return Field{key: key, val: *value, typ: FieldTypeFloat32}
}

func Float32s(key string, values []float32) Field {
	return Field{key: key, val: values, typ: FieldTypeFloat32s}
}

func Float64(key string, value float64) Field {
	return Field{key: key, val: value, typ: FieldTypeFloat64}
}

func Float64P(key string, value *float64) Field {
	if value == nil {
		return Field{key: key, val: "nil", typ: FieldTypeString}
	}
	return Field{key: key, val: *value, typ: FieldTypeFloat64}
}

func Float64s(key string, values []float64) Field {
	return Field{key: key, val: values, typ: FieldTypeFloat64s}
}

func Uint(key string, value uint) Field {
	return Field{key: key, val: value, typ: FieldTypeUint}
}

func UintP(key string, value *uint) Field {
	if value == nil {
		return Field{key: key, val: "nil", typ: FieldTypeString}
	}
	return Field{key: key, val: *value, typ: FieldTypeUint}
}

func Uint8(key string, value uint8) Field {
	return Field{key: key, val: value, typ: FieldTypeUint8}
}

func Uint8P(key string, value *uint8) Field {
	if value == nil {
		return Field{key: key, val: "nil", typ: FieldTypeString}
	}
	return Field{key: key, val: *value, typ: FieldTypeUint8}
}

func Uint16(key string, value uint16) Field {
	return Field{key: key, val: value, typ: FieldTypeUint16}
}

func Uint16P(key string, value *uint16) Field {
	if value == nil {
		return Field{key: key, val: "nil", typ: FieldTypeString}
	}
	return Field{key: key, val: *value, typ: FieldTypeUint16}
}

func Uint32(key string, value uint32) Field {
	return Field{key: key, val: value, typ: FieldTypeUint32}
}

func Uint32P(key string, value *uint32) Field {
	if value == nil {
		return Field{key: key, val: "nil", typ: FieldTypeString}
	}
	return Field{key: key, val: *value, typ: FieldTypeUint32}
}

func Uint64(key string, value uint64) Field {
	return Field{key: key, val: value, typ: FieldTypeUint64}
}

func Uint64P(key string, value *uint64) Field {
	if value == nil {
		return Field{key: key, val: "nil", typ: FieldTypeString}
	}
	return Field{key: key, val: *value, typ: FieldTypeUint64}
}

func Bool(key string, value bool) Field {
	return Field{key: key, val: value, typ: FieldTypeBool}
}

func BoolP(key string, value *bool) Field {
	if value == nil {
		return Field{key: key, val: "nil", typ: FieldTypeString}
	}
	return Field{key: key, val: *value, typ: FieldTypeBool}
}

func Time(key string, value time.Time) Field {
	return Field{key: key, val: value, typ: FieldTypeTime}
}

func TimeP(key string, value *time.Time) Field {
	if value == nil {
		return Field{key: key, val: "nil", typ: FieldTypeString}
	}
	return Field{key: key, val: *value, typ: FieldTypeTime}
}

func Duration(key string, value time.Duration) Field {
	return Field{key: key, val: value, typ: FieldTypeDuration}
}

func DurationP(key string, value *time.Duration) Field {
	if value == nil {
		return Field{key: key, val: "nil", typ: FieldTypeString}
	}
	return Field{key: key, val: *value, typ: FieldTypeDuration}
}

func Error(value error) Field {
	return Field{key: "error", val: value, typ: FieldTypeError}
}

func NamedError(key string, value error) Field {
	return Field{key: key, val: value, typ: FieldTypeError}
}

func Errors(key string, errs []error) Field {
	return Field{key: key, val: errs, typ: FieldTypeErrors}
}

func Any(key string, value any) Field {
	return Field{key: key, val: value, typ: FieldTypeAny}
}

func Fielder(key string, value LogFielder) Field {
	return Field{key: key, val: value, typ: FieldTypeFielder}
}

func Fielders[T LogFielder](key string, values []T) Field {
	vals := make([]LogFielder, 0, len(values))
	for _, v := range values {
		vals = append(vals, v)
	}
	return Field{key: key, valFielders: vals, typ: FieldTypeFielders}
}

func Group(key string, fields ...Field) Field {
	return Fielder(key, fieldGroup{Fields: fields})
}

type fieldGroup struct {
	Fields []Field
}

func (g fieldGroup) LogFields() []Field {
	return g.Fields
}
