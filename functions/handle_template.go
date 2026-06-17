package functions

import (
	"html/template"
	"net/http"
)

// render template for hmtl file
func TemplateRender(htmlfile string, w http.ResponseWriter, data any) {

	//also handle internal server error incases where code may break
	tmpl, err := template.ParseFiles("templates/" + htmlfile)
	if err != nil {
		http.Error(w, "Internal Server Error 1", http.StatusInternalServerError)
		return
	}
	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
