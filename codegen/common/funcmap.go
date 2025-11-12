package common

import (
	"fmt"
	"strings"
)

func RenderAllImports(ig ImportGroups) string {
	if len(ig.Standards) == 0 && len(ig.Externals) == 0 && len(ig.Internals) == 0 {
		return ""
	}

	var b strings.Builder

	render := func(i Import) {
		if i.Alias == "" {
			b.WriteString(fmt.Sprintf("%q\n", i.Path))
		} else {
			b.WriteString(fmt.Sprintf("%s %q\n", i.Alias, i.Path))
		}
	}

	b.WriteString("import (\n")
	for _, i := range ig.Standards {
		render(i)
	}

	b.WriteString("\n")
	for _, i := range ig.Externals {
		render(i)
	}

	b.WriteString("\n")
	for _, i := range ig.Internals {
		render(i)
	}

	b.WriteString(")\n")
	return b.String()
}

func RenderImports(is []Import) string {
	if len(is) == 0 {
		return ""
	}

	var b strings.Builder
	render := func(i Import) {
		if i.Alias == "" {
			b.WriteString(fmt.Sprintf("%q\n", i.Path))
		} else {
			b.WriteString(fmt.Sprintf("%s %q\n", i.Alias, i.Path))
		}
	}
	for _, i := range is {
		render(i)
	}
	return b.String()
}
