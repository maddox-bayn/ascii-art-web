package functions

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

package functions

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

func LoadBanner(bannerFile string) ([][]string, error) {
	// loadbanner
	data, err := os.ReadFile(fmt.Sprintf("banners/%s.txt", bannerFile))
	if err != nil {
		return nil, errors.New("error with banner file")
	}

	// remove first index
	orstring := string(data)[1:]
	// get each character as string
	splitedChar := strings.Split(orstring, "\n\n")

	asciiTable := make([][]string, 95)
	for i := 0; i < len(asciiTable); i++ {
		asciiTable[i] = strings.Split(splitedChar[i], "\n")
	}
	return asciiTable, nil
}

func IsValidate(text string) error {
	text = strings.ReplaceAll(text, "\r\n", "")
	text = strings.ReplaceAll(text, "\n", "")
	for _, r := range text {
		if r < 32 || r > 126 {
			return errors.New("character not in range")
		}
	}
	return nil
}

func HandleAscii(text string, asciiTable [][]string) (string, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	splitedText := strings.Split(text, "\n")

	var b strings.Builder
	for _, word := range splitedText {
		for i := 0; i < 8; i++ {
			for _, r := range word {
				b.WriteString(asciiTable[r-32][i])
			}
			b.WriteString("\n")
		}
	}
	return b.String(), nil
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
	data := PageData{
		Input:     input,
		Banner:    banner,
		Ascii_art: Ascii_art,
	}
	if download != "" {
		extention := r.FormValue("fileformat")
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("Content-Disposition", "attachment; filename=ascii-art"+extention)
		w.Header().Set("COntent-Lenght", fmt.Sprint(len(data.Ascii_art)))
		w.Write([]byte(data.Ascii_art))
		fmt.Println(len(data.Ascii_art))
	} else {
		TemplateRender("index.html", w, data)
	}
}
