package functions

import (
	"fmt"
	"os"
	"strings"
)

func ProcesAscii(input string, banner string) (string, error) {
	ascii_lines, err := preloadBanner(banner)
	if err != nil {
		return "error", err
	}

	asciiTable := renderASCIIto2D(ascii_lines)
	return drawASCII(input, asciiTable), nil
}

func preloadBanner(banner string) ([]string, error) {
	bdataasbyte, err := os.ReadFile("banners/" + banner + ".txt")
	if err != nil {
		return nil, fmt.Errorf("Internal sever error %e", err)
	}
	bannerdata := string(bdataasbyte)[1:]
	ascii_lines := strings.Split(bannerdata, "\n\n")
	return ascii_lines, nil
}

func renderASCIIto2D(ascii_lines []string) [][]string {
	asciiTable := make([][]string, 95)
	for i := range ascii_lines {
		asciiTable[i] = strings.Split(ascii_lines[i], "\n")
	}
	return asciiTable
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
