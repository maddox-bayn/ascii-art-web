package main

import (
	"html/template"
	"log"
	"net/http"
)

// Parse ONCE at startup — not inside the handler!
var tmpl = template.Must(
	template.ParseFiles("templates/index.html"),
)

type PageData struct {
	Input  string
	Output string
	Banner string
}

func handler(w http.ResponseWriter, r *http.Request) {
	input := r.FormValue("text")
	banner := r.FormValue("banner") // "standard", "shadow"

	// your ascii-art logic here
	output := renderASCII(input, banner)

	data := PageData{
		Input:  input,
		Output: output,
		Banner: banner,
	}

	// Execute writes directly to the ResponseWriter
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), 500)
	}
}

func main() {
	http.HandleFunc("/", handler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
