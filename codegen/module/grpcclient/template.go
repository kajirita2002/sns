package grpcclient

import (
	_ "embed"
	"text/template"

	"github.com/kajirita2002/sns/codegen/common"
	"github.com/kajirita2002/sns/protogo/codegen/codegengrpcclient"
)

//go:embed grpcclient.tpl
var grpcClientTemplate string

var funcMap = template.FuncMap{}

var grpcClientTpl = template.Must(template.
	New("grpcclient").
	Funcs(funcMap).
	Parse(grpcClientTemplate))

type TemplateParams struct {
	Package        string
	SourceFilePath string
	Services       []Service
}

type Service struct {
	*common.ProtoService[codegengrpcclient.ServiceOptionGrpcClient]
}
