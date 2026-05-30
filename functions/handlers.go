package functions

import (
	"net/http"
)

type PageData struct {
	Input     string
	Ascii_art string
	Banner    string
}

func Handler(w http.ResponseWriter,
	r *http.Request) {

}

func HandleAscii(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "405 | Method Not Allowed: Use POST: ", http.StatusInternalServerError)
		return
	}
	input := r.FormValue("userinput")
	banner := r.FormValue("banner")
	if !ValideInput(input) {
		http.Error(w, "400 | Bad Request: Invalid Input. Input must be printable ascii-character in range 32-126", http.StatusBadRequest)
		return
	}
	Ascii_art, err := ProcesAscii(input, banner)
	if err != nil {
		http.Error(w, "500 Internal Sever Error: ", http.StatusInternalServerError)
	}
	data := PageData{
		Input:     input,
		Banner:    banner,
		Ascii_art: Ascii_art,
	}
	TemplateRender("index.html", w, data)
}
