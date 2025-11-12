package grpcclient

import (
	pgs "github.com/lyft/protoc-gen-star/v2"
	pgsgo "github.com/lyft/protoc-gen-star/v2/lang/go"

	"github.com/kajirita2002/sns/codegen/common"
	"github.com/kajirita2002/sns/protogo/codegen/codegengrpcclient"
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
	return "codegen/grpcclient"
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

	allServices := f.Services()
	if len(allServices) == 0 {
		return
	}

	var (
		filename = common.OutputFileName(m.ctx, f, m.Name())
		params   = TemplateParams{
			Package:        m.ctx.PackageName(f).String(),
			SourceFilePath: f.Name().String(),
			Services:       make([]Service, 0, len(allServices)),
		}
	)

	for _, s := range allServices {
		ps := common.ParseProtoService[codegengrpcclient.ServiceOptionGrpcClient](
			m.ctx,
			m.ModuleBase,
			s,
			codegengrpcclient.E_Service,
		)
		svc := Service{
			ProtoService: &ps,
		}
		if svc.Option.Enabled {
			params.Services = append(params.Services, svc)
		}
	}

	if len(params.Services) == 0 {
		return
	}

	out, err := common.RenderGoTemplate(grpcClientTpl, params)
	m.CheckErr(err, "unable to render template")

	m.AddGeneratorFile(filename, out)
}
