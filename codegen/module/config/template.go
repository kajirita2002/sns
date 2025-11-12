package config

import (
	_ "embed"
	"text/template"

	"github.com/kajirita2002/sns/codegen/common"
	"github.com/kajirita2002/sns/protogo/codegen/codegenconfig"
)

//go:embed config.tpl
var configTemplate string

var funcMap = template.FuncMap{
	"RenderImports":                   common.RenderImports,
	"RenderFieldTag":                  RenderFieldTag,
	"RenderRepeatedFieldDefaultValue": RenderRepeatedFieldDefaultValue,
	"RenderEnvNameList":               RenderEnvNameList,
	"RenderYAMLNameList":              RenderYAMLNameList,
}

var configTpl = template.Must(template.
	New("config").
	Funcs(funcMap).
	Parse(configTemplate))

type TemplateParams struct {
	Package        string
	SourceFilePath string
	Imports        common.ImportGroups
	Messages       []Message
}

type Message struct {
	*common.ProtoMessage[
		codegenconfig.MessageOptionConfig,
		codegenconfig.FieldOptionConfig,
	]
}

type Field = common.ProtoField[codegenconfig.MessageOptionConfig, codegenconfig.FieldOptionConfig]
