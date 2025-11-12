package common

import (
	"strings"

	pgs "github.com/lyft/protoc-gen-star/v2"
	pgsgo "github.com/lyft/protoc-gen-star/v2/lang/go"
)

func IsGenModuleEnabled(ctx pgsgo.Context, moduleName string) bool {
	const key = "enable_codegen_modules"
	modules := strings.Split(ctx.Params().Str(key), ";")
	shortName := strings.TrimPrefix(moduleName, "codegen/")

	for _, m := range modules {
		if m == shortName {
			return true
		}
	}

	return false
}

func FindImportsFromProto(ctx pgsgo.Context, f pgs.File, ignores []string) ImportGroups {
	ignoresMap := make(map[string]struct{}, len(ignores))
	for _, ignore := range ignores {
		ignoresMap[ignore] = struct{}{}
	}

	groups := ImportGroups{}
	outputPath := ctx.OutputPath(f).String()

	for _, i := range f.Imports() {
		importPath := ctx.ImportPath(i).String()
		// Ignore self import.
		if strings.HasPrefix(outputPath, importPath) {
			continue
		}
		// Ignore ignored imports.
		if _, ok := ignoresMap[importPath]; ok {
			continue
		}
		// Ignore import from codegen directory.
		if strings.HasPrefix(importPath, "github.com/kajirita2002/sns/protogo/codegen") {
			continue
		}

		ip := Import{Path: importPath}
		if strings.HasPrefix(importPath, "github.com/kajirita2002/sns/protogo") {
			groups.Internals = append(groups.Internals, ip)
		} else {
			groups.Externals = append(groups.Externals, ip)
		}
	}

	return groups
}
