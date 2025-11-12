package log

import "github.com/kajirita2002/sns/codegen/common"

func LogFuncNameFromFieldType(fd *Field) string {
	funcNameWithOptional := func(name string) string {
		if fd.IsOptional {
			return name + "P"
		} else {
			return name
		}
	}

	switch fd.GoTypeWithoutPointer {
	case common.GoTypeInt32:
		return funcNameWithOptional("Int32")
	case common.GoTypeInt64:
		return funcNameWithOptional("Int64")
	case common.GoTypeInt:
		return funcNameWithOptional("Int")
	case common.GoTypeFloat32:
		return funcNameWithOptional("Float32")
	case common.GoTypeFloat64:
		return funcNameWithOptional("Float64")
	case common.GoTypeString:
		return funcNameWithOptional("String")
	case common.GoTypeBool:
		return funcNameWithOptional("Bool")
	case common.GoTypeDuration:
		return funcNameWithOptional("Duration")
	case common.GoTypeTime:
		return funcNameWithOptional("Time")
	}

	if fd.IsMessage {
		return "Fielder"
	}
	if fd.IsRepeated && fd.ElementIsMessage {
		return "Fielders"
	}

	return "Any"
}

func ZapLogFuncNameFromFieldType(fd *Field) string {
	switch fd.GoType {
	case common.GoTypeInt32:
		return "AddInt32"
	case common.GoTypeInt64:
		return "AddInt64"
	case common.GoTypeInt:
		return "AddInt"
	case common.GoTypeFloat32:
		return "AddFloat32"
	case common.GoTypeFloat64:
		return "AddFloat64"
	case common.GoTypeString:
		return "AddString"
	case common.GoTypeBool:
		return "AddBool"
	case common.GoTypeDuration:
		return "AddDuration"
	case common.GoTypeTime:
		return "AddTime"
	}

	return "AddReflected"
}

func MaxLogFieldCount(m Message) int {
	var count int
	for _, f := range m.Fields {
		if f.Option.Loggable || f.Option.LoggableWithMask {
			count++
		}
	}
	return count
}
