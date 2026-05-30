package functions

import (
	"html/template"
	"net/http"
)

// render template for hmtl file
func TemplateRender(htmlfile string, w http.ResponseWriter, data any) {

	var tmpl *template.Template

	tmpl = template.Must(tmpl.ParseFiles("templates/"+htmlfile))
	tmpl.Execute(w, data)
}
