package common

import (
	"bytes"
	"text/template"
)

func RenderGoTemplate(tpl *template.Template, params any) (string, error) {
	buf := bytes.Buffer{}
	if err := tpl.Execute(&buf, params); err != nil {
		return "", err
	}
	return buf.String(), nil
}
