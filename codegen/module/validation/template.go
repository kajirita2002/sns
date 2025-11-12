package validation

import (
	_ "embed"
	"text/template"

	"github.com/kajirita2002/sns/codegen/common"
	"github.com/kajirita2002/sns/protogo/codegen/codegenvalidation"
)

//go:embed validation.tpl
var validationTemplate string

var funcMap = template.FuncMap{
	"RenderImports":                 common.RenderImports,
	"RenderValidatorFuncCalling":    RenderValidatorFuncCalling,
	"RenderValidatorInitialization": RenderValidatorInitialization,
	"RenderFieldRuleExpression":     RenderFieldRuleExpression,
	"RenderMessageRuleExpression":   RenderMessageRuleExpression,
	"FieldHasValidationRule":        FieldHasValidationRule,
}

var validationTpl = template.Must(template.
	New("validation").
	Funcs(funcMap).
	Parse(validationTemplate))

type TemplateParams struct {
	Imports        common.ImportGroups
	Package        string
	SourceFilePath string
	Messages       []Message
}

type Message struct {
	*common.ProtoMessage[
		codegenvalidation.MessageOptionValidation,
		codegenvalidation.FieldOptionValidation,
	]
}

type Field = common.ProtoField[codegenvalidation.MessageOptionValidation, codegenvalidation.FieldOptionValidation]
