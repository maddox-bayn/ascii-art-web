package main

import (
	ft "ascii/functions"
	"fmt"
	"html/template"
	"log"
	"net/http"
)

// main entry and caller of the program
func main() {
	// preload banner into map[string][][]string at the start of the program and log error if not nil
	err := ft.PreloadBanner()
	if err != nil {
		log.Fatal(err)
	}
	// render template files at start of the program
	ft.Tmpl = template.Must(template.ParseFiles("templates/index.html", "templates/about.html"))
	fileServer := http.FileServer(http.Dir("./statics"))
	http.Handle("/statics/", http.StripPrefix("/statics/", fileServer))
	http.HandleFunc("/", ft.Handler)
	fmt.Println("Starting sever on localhost port http://localhost:8000")
	if err := http.ListenAndServe(":8000", nil); err != nil {
		log.Fatal(err)
	}
}
