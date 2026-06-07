package functions

import (
	"net/http"
)

// template definition of user data
type PageData struct {
	Input     string
	Ascii_art string
	Banner    string
}

func Handler(w http.ResponseWriter,
	r *http.Request) {
	switch r.URL.Path {
	case "/":
		if r.Method != http.MethodGet {
			http.Error(
				w,
				"Method Not Allowed",
				http.StatusMethodNotAllowed,
			)
			return
		}
		TemplateRender("index.html", w, nil)
	case "/ascii-art":
		if r.Method != http.MethodPost {
			http.Error(
				w,
				"Method Not Allowed",
				http.StatusMethodNotAllowed,
			)
			return
		}
		HandleAscii(w, r)
	case "/about":
		TemplateRender("about.html", w, nil)
	default:
		http.NotFound(w, r)
		return

	}

}

func HandleAscii(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "405 | Method Not Allowed: Use POST: ", http.StatusInternalServerError)
		return
	}
	input := r.FormValue("userinput")
	banner := r.FormValue("banner")
	if !ValidateInput(w, input) {
		return
	}
	Ascii_art, err := ProcesAscii(input, banner)
	if err != nil {
		http.Error(
			w,
			"500 Internal Server Error",
			http.StatusInternalServerError,
		)
		return
	}
	data := PageData{
		Input:     input,
		Banner:    banner,
		Ascii_art: Ascii_art,
	}
	TemplateRender("index.html", w, data)
}
