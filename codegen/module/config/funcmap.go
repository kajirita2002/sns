package config

import (
	"fmt"
	"strings"

	"github.com/kajirita2002/sns/codegen/common"
	"github.com/kajirita2002/sns/protogo/codegen/codegenconfig"
)

func RenderFieldTag(f *Field) string {
	parts := make([]string, 0, 3)
	envName := f.Option.EnvName
	if envName == "" {
		envName = f.ScreamingSnakeName
	}

	if f.Option.EnvPrefix != "" {
		// If the env prefix is specified, use it.
		parts = append(parts, "", "prefix="+f.Option.EnvPrefix)
	} else if f.IsMessage {
		// If the field is a message, use the message name as the env prefix.
		parts = append(parts, "", "prefix="+envName+"_")
	} else {
		parts = append(parts, envName)
	}

	// Add overwrite flag to force overwriting existing non-zero struct values
	// if the environment variable was provided.
	// Ref:https://github.com/sethvargo/go-envconfig
	parts = append(parts, "overwrite")

	// Do not initialize struct fields unless environment variables were provided.
	if f.IsOptional {
		parts = append(parts, "noinit")
	}

	if f.Option.Default != "" {
		parts = append(parts, "default="+f.Option.Default)
	}

	return fmt.Sprintf(`env:"%s" json:"%s" yaml:"%s"`, strings.Join(parts, ", "), f.LowerCamelName, f.LowerCamelName)
}

func RenderRepeatedFieldDefaultValue(f *Field) (string, error) {
	if !f.IsRepeated {
		return "", fmt.Errorf("field %s is not repeated", f.Name)
	}

	parts := strings.Split(f.Option.Default, ",")

	if f.GoType == "[]string" {
		for i, part := range parts {
			parts[i] = fmt.Sprintf("%q", strings.TrimSpace(part))
		}
		return fmt.Sprintf("[]string{%s}", strings.Join(parts, ", ")), nil
	}

	for i, part := range parts {
		parts[i] = strings.TrimSpace(part)
	}
	return fmt.Sprintf("%s{%s}", f.GoType, strings.Join(parts, ", ")), nil
}

func RenderEnvNameList(m Message, prefix string) string {
	ns := buildMessageEnvNames(m.ProtoMessage, prefix)
	return strings.Join(ns, "\n")
}

func buildMessageEnvNames(m *common.ProtoMessage[codegenconfig.MessageOptionConfig, codegenconfig.FieldOptionConfig], prefix string) []string {
	out := make([]string, 0, len(m.Fields))
	for _, f := range m.Fields {
		out = append(out, buildFieldEnvNames(f, prefix)...)
	}
	return out
}

func buildFieldEnvNames(f *Field, prefix string) []string {
	if em := f.EmbedMessage; em != nil {
		if f.GoType != "time.Duration" && f.GoType != "time.Time" {
			fieldPrefix := f.Option.EnvPrefix
			if fieldPrefix == "" {
				fieldPrefix = f.ScreamingSnakeName + "_"
			}
			return buildMessageEnvNames(em, prefix+fieldPrefix)
		}
	}

	envName := f.Option.EnvName
	if envName == "" {
		envName = f.ScreamingSnakeName
	}

	return []string{prefix + envName}
}

func RenderYAMLNameList(m Message) string {
	ns := buildMessageYAMLNames(m.ProtoMessage, 0)

	var sb strings.Builder
	for i, n := range ns {
		sb.WriteString(strings.Repeat("  ", n.Depth))
		sb.WriteString(n.Name)
		if i < len(ns)-1 {
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

type yamlNode struct {
	Name  string
	Depth int
}

func buildMessageYAMLNames(m *common.ProtoMessage[codegenconfig.MessageOptionConfig, codegenconfig.FieldOptionConfig], depth int) []yamlNode {
	out := make([]yamlNode, 0, len(m.Fields))
	for _, f := range m.Fields {
		out = append(out, buildFieldYAMLNames(f, depth)...)
	}
	return out
}

func buildFieldYAMLNames(f *Field, depth int) []yamlNode {
	var out []yamlNode

	if em := f.EmbedMessage; em != nil {
		switch f.GoType {
		case "time.Duration":
			out = append(out, yamlNode{
				Name:  fmt.Sprintf("%s: duration", f.LowerCamelName),
				Depth: depth,
			})
		case "time.Time":
			out = append(out, yamlNode{
				Name:  fmt.Sprintf("%s: time", f.LowerCamelName),
				Depth: depth,
			})
		default:
			out = append(out, yamlNode{
				Name:  fmt.Sprintf("%s:", f.LowerCamelName),
				Depth: depth,
			})
			out = append(out, buildMessageYAMLNames(em, depth+1)...)
		}
	} else {
		out = append(out, yamlNode{
			Name:  fmt.Sprintf("%s: %s", f.LowerCamelName, f.GoTypeWithoutPointer),
			Depth: depth,
		})
	}

	return out
}
