package model

import (
	_ "embed"
	"text/template"

	"github.com/kajirita2002/sns/codegen/common"
	"github.com/kajirita2002/sns/protogo/codegen/codegenmodel"
)

//go:embed model.tpl
var modelTemplate string

var funcMap = template.FuncMap{}

var modelTpl = template.Must(template.
	New("model").
	Funcs(funcMap).
	Parse(modelTemplate))

type TemplateParams struct {
	Package        string
	SourceFilePath string
	Messages       []Message
}

type Message struct {
	*common.ProtoMessage[
		codegenmodel.MessageOptionModel,
		codegenmodel.FieldOptionModel,
	]
}
