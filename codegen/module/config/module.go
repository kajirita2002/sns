package config

import (
	"fmt"
	"strconv"
	"time"

	pgs "github.com/lyft/protoc-gen-star/v2"
	pgsgo "github.com/lyft/protoc-gen-star/v2/lang/go"

	"github.com/kajirita2002/sns/codegen/common"
	"github.com/kajirita2002/sns/protogo/codegen/codegenconfig"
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
	return "codegen/config"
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
			codegenconfig.MessageOptionConfig,
			codegenconfig.FieldOptionConfig,
		](
			m.ctx,
			m.ModuleBase,
			pm,
			codegenconfig.E_Message,
			codegenconfig.E_Field,
		)
		msg := Message{
			ProtoMessage: &cm,
		}
		if err := validateMessage(msg); err != nil {
			m.CheckErr(err, "invalid message")
		}

		params.Messages = append(params.Messages, msg)
	}

	if needYAMLPackage(params.Messages) {
		params.Imports.Externals = append(params.Imports.Externals,
			common.Import{
				Path: "gopkg.in/yaml.v3",
			},
		)
	}

	importsFromProto := common.FindImportsFromProto(m.ctx, f, nil)
	params.Imports = common.MergeImportGroups(params.Imports, importsFromProto)

	out, err := common.RenderGoTemplate(configTpl, params)
	m.CheckErr(err, "unable to render template")

	m.AddGeneratorFile(filename, out)
}

func needYAMLPackage(messages []Message) bool {
	return len(messages) > 0
}

// Validate the message epecially the option part such as default value
// to early detect the error at generation time.
func validateMessage(msg Message) error {
	for _, f := range msg.Fields {
		if err := validateDefaultValue(f.GoType, f.Option.Default); err != nil {
			return fmt.Errorf("invalid default value %q for field %s: %w", f.Option.Default, f.Name, err)
		}
	}
	return nil
}

func validateDefaultValue(t common.GoType, v string) error {
	if v == "" {
		return nil
	}

	// Do not validate slice type.
	if t.IsSlice() {
		return nil
	}

	switch t {
	case common.GoTypeInt, common.GoTypeInt32, common.GoTypeInt64:
		if _, err := strconv.ParseInt(v, 10, 64); err != nil {
			return err
		}
	case common.GoTypeFloat32, common.GoTypeFloat64:
		if _, err := strconv.ParseFloat(v, 64); err != nil {
			return err
		}
	case common.GoTypeBool:
		if _, err := strconv.ParseBool(v); err != nil {
			return err
		}
	case common.GoTypeString:
		return nil
	case common.GoTypeDuration:
		if _, err := time.ParseDuration(v); err != nil {
			return err
		}
	case common.GoTypeTime:
		if _, err := time.Parse(time.RFC3339, v); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported type %q", t)
	}

	return nil
}
