package log

import (
	pgs "github.com/lyft/protoc-gen-star/v2"
	pgsgo "github.com/lyft/protoc-gen-star/v2/lang/go"

	"github.com/kajirita2002/sns/codegen/common"
	"github.com/kajirita2002/sns/protogo/codegen/codegenlog"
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
	return "codegen/log"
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
		cm := common.ParseProtoMessage[codegenlog.MessageOptionLog, codegenlog.FieldOptionLog](
			m.ctx,
			m.ModuleBase,
			pm,
			codegenlog.E_Message,
			codegenlog.E_Field,
		)

		msg := Message{
			ProtoMessage: &cm,
		}
		msg.LoggableWithMaskFields, msg.LoggableInlineFields, msg.LoggableOutlineFields, msg.NoLogFields = groupLogFields(msg)

		params.Messages = append(params.Messages, msg)
	}

	out, err := common.RenderGoTemplate(logTpl, params)
	m.CheckErr(err, "unable to render template")

	m.AddGeneratorFile(filename, out)
}

func groupLogFields(m Message) (loggableWithMaskFields, loggableInlineFields, loggableOutlineFields, noLogFields []*Field) {
	for _, f := range m.Fields {
		if f.Option.LoggableWithMask {
			loggableWithMaskFields = append(loggableWithMaskFields, f)
			continue
		}
		if f.Option.Loggable {
			if !f.IsMessage {
				loggableInlineFields = append(loggableInlineFields, f)
			} else {
				loggableOutlineFields = append(loggableOutlineFields, f)
			}
			continue
		}
		noLogFields = append(noLogFields, f)
	}
	return
}
