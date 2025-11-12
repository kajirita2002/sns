package validation

import (
	pgs "github.com/lyft/protoc-gen-star/v2"
	pgsgo "github.com/lyft/protoc-gen-star/v2/lang/go"

	"github.com/kajirita2002/sns/codegen/common"
	"github.com/kajirita2002/sns/protogo/codegen/codegenvalidation"
)

type Module struct {
	*pgs.ModuleBase
	ctx pgsgo.Context
}

func New() *Module {
	return &Module{
		ModuleBase: &pgs.ModuleBase{},
	}
}

func (m *Module) InitContext(c pgs.BuildContext) {
	m.ModuleBase.InitContext(c)
	m.ctx = pgsgo.InitContext(c.Parameters())
}

func (m *Module) Name() string {
	return "codegen/validation"
}

func (m *Module) Execute(targets map[string]pgs.File, pkgs map[string]pgs.Package) []pgs.Artifact {
	if !common.IsGenModuleEnabled(m.ctx, m.Name()) {
		return nil
	}

	for _, t := range targets {
		m.genFile(t)
	}

	return m.Artifacts()
}

func (m *Module) genFile(f pgs.File) {
	m.Push(f.Name().String())
	defer m.Pop()

	var (
		filename    = common.OutputFileName(m.ctx, f, m.Name())
		allMessages = f.AllMessages()
		params      = TemplateParams{
			Package:        m.ctx.PackageName(f).String(),
			SourceFilePath: f.Name().String(),
			Messages:       make([]Message, 0, len(allMessages)),
		}
	)

	for _, pm := range allMessages {
		cm := common.ParseProtoMessage[
			codegenvalidation.MessageOptionValidation,
			codegenvalidation.FieldOptionValidation,
		](
			m.ctx,
			m.ModuleBase,
			pm,
			codegenvalidation.E_Message,
			codegenvalidation.E_Field,
		)
		msg := Message{
			ProtoMessage: &cm,
		}
		err := validateRuleExpressions(msg)
		m.CheckErr(err, "failed to validate rule expressions")

		// Merge rule into rules in message and field to easier handle in template.
		if msg.Option.Rule != nil {
			msg.Option.Rules = append(msg.Option.Rules, msg.Option.Rule)
		}
		for _, f := range msg.Fields {
			if f.Option.Rule != nil {
				f.Option.Rules = append(f.Option.Rules, f.Option.Rule)
			}
		}

		params.Messages = append(params.Messages, msg)
	}

	if needValidatorPackage(params.Messages) {
		params.Imports.Internals = append(params.Imports.Internals,
			common.Import{
				Alias: "validator",
				Path:  "github.com/kajirita2002/sns/go/pkg/validator",
			},
		)
	}

	out, err := common.RenderGoTemplate(validationTpl, params)
	m.CheckErr(err, "unable to render template")

	m.AddGeneratorFile(filename, out)
}

func validateRuleExpressions(msg Message) error {
	return nil
}

func needValidatorPackage(msgs []Message) bool {
	for _, msg := range msgs {
		if msg.Option.Rule != nil {
			return true
		}
		if len(msg.Option.Rules) > 0 {
			return true
		}
		for _, f := range msg.Fields {
			if f.Option.Rule != nil {
				return true
			}
			if len(f.Option.Rules) > 0 {
				return true
			}
			if f.Option.If != "" {
				return true
			}
			if len(f.Option.ValidatorFuncs) > 0 {
				return true
			}
			// We also need the validator package to check its child fields.
			if f.IsMessage {
				return true
			}
		}
	}
	return false
}
