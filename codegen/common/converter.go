package common

import (
	"fmt"
	"path/filepath"
	"strings"

	pgs "github.com/lyft/protoc-gen-star/v2"
	pgsgo "github.com/lyft/protoc-gen-star/v2/lang/go"
)

func DetermineGoType(t pgsgo.TypeName, optional bool) GoType {
	valueType := strings.TrimPrefix(t.String(), "*")

	if valueType == "codegen.Duration" {
		valueType = "time.Duration"
	}
	if valueType == "codegen.Timestamp" {
		valueType = "time.Time"
	}

	if optional {
		return GoType(fmt.Sprintf("*%s", valueType))
	}

	return GoType(valueType)
}

func ShortModuleName(moduleName string) string {
	return strings.TrimPrefix(moduleName, "codegen/")
}

func OutputFileName(ctx pgsgo.Context, f pgs.File, moduleName string) string {
	shortName := ShortModuleName(moduleName)
	dir, fileName := filepath.Split(f.Name().String())
	fileName = strings.TrimSuffix(fileName, ".proto")

	const key = "codegen_output_path"
	specifiedOutputPath := ctx.Params().Str(key)

	if specifiedOutputPath != "" {
		return fmt.Sprintf("%s.%s.gen.go", filepath.Join(specifiedOutputPath, fileName), shortName)
	}

	return fmt.Sprintf("%s.%s.gen.go", filepath.Join(dir, fileName), shortName)
}
