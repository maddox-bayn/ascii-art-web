package ascii

import (
	"errors"
	"strings"
)

func ProcesAscii(input string, banner string) (string, error) {
	//check if banner has any internal error
	if _, ok := Ascii_table[banner]; !ok {
		return "", errors.New("Internal Server Error")
	}
	// return the ascii art representation from the the draw function
	return drawASCII(input, Ascii_table[banner]), nil
}

// drawASCII used to draw  and return the ascii representation as a string
func drawASCII(input string, asciiTable [][]string) string {
	var art strings.Builder
	input = strings.ReplaceAll(input, "\r", "")
	splitedInput := strings.Split(input, "\n")
	for _, word := range splitedInput {
		// handling cases of new line
		if word == "" {
			art.WriteString("\n")
			continue
		}
		for i := 0; i < 8; i++ {
			for _, char := range word {
				art.WriteString(asciiTable[char-32][i])
			}
			art.WriteString("\n")
		}
	}
	return art.String()
}
