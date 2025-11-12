package log

import (
	_ "embed"
	"text/template"

	"github.com/kajirita2002/sns/codegen/common"
	"github.com/kajirita2002/sns/protogo/codegen/codegenlog"
)

//go:embed log.tpl
var logTemplate string

var funcMap = template.FuncMap{
	"LogFuncName":      LogFuncNameFromFieldType,
	"ZapLogFuncName":   ZapLogFuncNameFromFieldType,
	"MaxLogFieldCount": MaxLogFieldCount,
}

var logTpl = template.Must(template.
	New("log").
	Funcs(funcMap).
	Parse(logTemplate))

type TemplateParams struct {
	Package        string
	SourceFilePath string
	Messages       []Message
}

type Message struct {
	*common.ProtoMessage[
		codegenlog.MessageOptionLog,
		codegenlog.FieldOptionLog,
	]
	LoggableWithMaskFields []*Field
	LoggableInlineFields   []*Field
	LoggableOutlineFields  []*Field
	NoLogFields            []*Field
}

type Field = common.ProtoField[codegenlog.MessageOptionLog, codegenlog.FieldOptionLog]
