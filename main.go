package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

type PageData struct {
	Input     string
	Ascii_art string
	Banner    string
}

func HandleHome(w http.ResponseWriter,
	r *http.Request) {
	tmpl.Execute(w, nil)
}

func HandleAscii(w http.ResponseWriter, r *http.Request) {
	input := r.FormValue("userinput")
	banner := r.FormValue("banner")
	Ascii_art, err := ProcesAscii(input, banner)
	if err != nil {
		http.Error(w, "500 Internal Sever Error: ", http.StatusInternalServerError)
	}
	data := PageData{
		Input:     input,
		Banner:    banner,
		Ascii_art: Ascii_art,
	}
	tmpl.Execute(w, data)
}

var tmpl *template.Template

func main() {
	tmpl = template.Must(tmpl.ParseFiles("index.html"))
	http.HandleFunc("/", HandleHome)
	http.HandleFunc("/ascii-art", HandleAscii)
	fmt.Println("Starting sever on localhost port :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
