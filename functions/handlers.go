package ascii

import (
	"fmt"
	"net/http"
)

// template definition of user data
type PageData struct {
	Input     string
	Ascii_art string
	Banner    string
}

// Router traffic used for incomming path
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
		if r.Method != http.MethodGet {
			http.Error(
				w,
				"Method Not Allowed",
				http.StatusMethodNotAllowed,
			)
			return
		}
		TemplateRender("about.html", w, nil)
	default:
		http.NotFound(w, r)
		return

	}

}
// handler for the /ascii-art path for render ascii re
func HandleAscii(w http.ResponseWriter, r *http.Request) {
	// checking method because form return form 
	if r.Method != http.MethodPost {
		http.Error(w, "405 | Method Not Allowed: Use POST: ", http.StatusMethodNotAllowed)
		return
	}
	// getting formvalue from the request form 
	input := r.FormValue("userinput")
	banner := r.FormValue("banner")
	download := r.FormValue("download")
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
	// instance of the page data to be reptesented
	data := PageData{
		Input:     input,
		Banner:    banner,
		Ascii_art: Ascii_art,
	}
	// if download needed, get the filetype and extention and set response header if not render template
	if download != "" {
		extention := r.FormValue("fileformat")
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("Content-Disposition", "attachment; filename=ascii-art"+extention)
		w.Header().Set("Content-Length", fmt.Sprint(len(data.Ascii_art)))
		w.Write([]byte(data.Ascii_art))
	} else {
		TemplateRender("index.html", w, data)
	}
}
