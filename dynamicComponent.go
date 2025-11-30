package main

import (
	"fmt"
	"html/template"
)

const templateTemplate = `
{{define "%[1]s.table"}}
    <table class="{{.Class}}">
        <thead>
        <tr>{{range .Headers}}<th>{{.}}</th>{{end}}</tr>
        </thead>
        <tbody>
        {{ block "%[1]s.table-body" . }}{{end}}
        </tbody>
    </table>
{{end}}
`

func registerTableComponent(t *template.Template, prefix string) {
	src := fmt.Sprintf(templateTemplate, prefix)
	t = template.Must(t.Parse(src))
}
