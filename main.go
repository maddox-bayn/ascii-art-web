package main

import (
	ft "ascii/functions"
	"fmt"
	"html/template"
	"log"
	"net/http"
)

var Ascii_table map[string][][]string

func main() {
	// render template files at start of the program
	ft.Tmpl = template.Must(template.ParseFiles("templates/index.html", "templates/about.html"))
	// main entry and caller of the program
	fileServer := http.FileServer(http.Dir("./statics"))
	http.Handle("/statics/", http.StripPrefix("/statics/", fileServer))
	http.HandleFunc("/", ft.Handler)
	fmt.Println("Starting sever on localhost port http://localhost:8000")
	if err := http.ListenAndServe(":8000", nil); err != nil {
		log.Fatal(err)
	}
}
