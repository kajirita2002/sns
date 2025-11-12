package common

import "strings"

type GoType string

const (
	GoTypeBool     GoType = "bool"
	GoTypeInt      GoType = "int"
	GoTypeInt32    GoType = "int32"
	GoTypeInt64    GoType = "int64"
	GoTypeUint32   GoType = "uint32"
	GoTypeUint64   GoType = "uint64"
	GoTypeFloat32  GoType = "float32"
	GoTypeFloat64  GoType = "float64"
	GoTypeString   GoType = "string"
	GoTypeBytes    GoType = "[]byte"
	GoTypeTime     GoType = "time.Time"
	GoTypeDuration GoType = "time.Duration"
)

func (t GoType) WithoutPointer() GoType {
	return GoType(strings.TrimPrefix(string(t), "*"))
}

func (t GoType) IsNumber() bool {
	wtp := t.WithoutPointer()
	switch wtp {
	case GoTypeInt, GoTypeInt32, GoTypeInt64, GoTypeUint32, GoTypeUint64, GoTypeFloat32, GoTypeFloat64:
		return true
	}
	return false
}

func (t GoType) IsSlice() bool {
	wtp := t.WithoutPointer()
	return strings.HasPrefix(string(wtp), "[]")
}

func (t GoType) IsStruct() bool {
	wtp := t.WithoutPointer()
	if t.IsSlice() {
		return false
	}
	switch wtp {
	case GoTypeBool, GoTypeInt, GoTypeInt32, GoTypeInt64, GoTypeUint32, GoTypeUint64, GoTypeFloat32, GoTypeFloat64, GoTypeString, GoTypeBytes, GoTypeTime, GoTypeDuration:
		return false
	}
	return true
}

type ProtoMessage[MO any, FO any] struct {
	Name               string
	LowerCamelName     string
	LowerSnakeName     string
	ScreamingSnakeName string
	Fields             []*ProtoField[MO, FO]
	Option             MO
}

type ProtoField[MO any, FO any] struct {
	Name                 string
	LowerCamelName       string
	LowerSnakeName       string
	ScreamingSnakeName   string
	Type                 string
	GoType               GoType
	GoTypeWithoutPointer GoType
	IsNumber             bool
	IsMessage            bool
	EmbedMessage         *ProtoMessage[MO, FO]
	IsOptional           bool
	IsRepeated           bool
	ElementIsMessage     bool
	Option               FO
}

type ProtoMethod struct {
	Name string
}

type ProtoService[SO any] struct {
	Name                   string
	LowerCamelCaseName     string
	LowerSnakeCaseName     string
	ScreamingSnakeCaseName string
	Methods                []*ProtoMethod
	Option                 SO
}

type Import struct {
	Alias string
	Path  string
}

type ImportGroups struct {
	Standards []Import
	Externals []Import
	Internals []Import
}

func MergeImportGroups(groups ...ImportGroups) ImportGroups {
	var result ImportGroups
	for _, g := range groups {
		result.Standards = append(result.Standards, g.Standards...)
		result.Externals = append(result.Externals, g.Externals...)
		result.Internals = append(result.Internals, g.Internals...)
	}
	return result
}
