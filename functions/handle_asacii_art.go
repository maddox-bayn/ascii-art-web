package ascii

import (
	"fmt"
	"os"
	"strings"
)

func ProcesAscii(input string, banner string) (string, error) {
	ascii_lines, err := PreloadBanner(banner)
	if err != nil {
		return "error", err
	}

	asciiTable := renderASCIIto2D(ascii_lines)
	return drawASCII(input, asciiTable), nil
}


func drawASCII(input string, asciiTable [][]string) string {
	var b strings.Builder
	var result strings.Builder
	input = strings.ReplaceAll(input, "\r", "")
	splitedInput := strings.Split(input, "\n")
	for _, word := range splitedInput {
		if word == "" {
			result.WriteString("\n")
			continue
		}
		for i := 0; i < 8; i++ {
			for _, char := range word {
				b.WriteString(asciiTable[char-32][i])
			}
			result.WriteString(b.String())
			result.WriteString("\n")
			b.Reset()
		}
	}
	return result.String()
}
