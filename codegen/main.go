package main

import (
	"os"

	pgs "github.com/lyft/protoc-gen-star/v2"
	pgsgo "github.com/lyft/protoc-gen-star/v2/lang/go"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/kajirita2002/sns/codegen/module/config"
	"github.com/kajirita2002/sns/codegen/module/grpcclient"
	"github.com/kajirita2002/sns/codegen/module/log"
	"github.com/kajirita2002/sns/codegen/module/model"
	"github.com/kajirita2002/sns/codegen/module/validation"
)

func main() {
	goFmtDisabled := os.Getenv("CODEGEN_GOFMT_DISABLED") == "true"

	// Set of post processors.
	postProcessors := []pgs.PostProcessor{}
	if !goFmtDisabled {
		postProcessors = append(postProcessors, pgsgo.GoFmt())
	}

	// Set of modules.
	// When you add a new module, you need to add it to this list.
	modules := []pgs.Module{
		model.New(),
		log.New(),
		config.New(),
		validation.New(),
		grpcclient.New(),
	}

	// Set of init options.
	optional := uint64(pluginpb.CodeGeneratorResponse_FEATURE_PROTO3_OPTIONAL)
	initOptions := []pgs.InitOption{
		pgs.DebugEnv("DEBUG"),
		pgs.SupportedFeatures(&optional),
	}

	// Start codegen.
	pgs.Init(initOptions...).
		RegisterModule(modules...).
		RegisterPostProcessor(postProcessors...).
		Render()
}
