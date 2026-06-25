package ascii

import (
	"fmt"
	"os"
	"strings"
)

var Ascii_table map[string][][]string

func PreloadBanner() (*map[string][][]string, error) {
	standardbyte, err := os.ReadFile("banners/standard.txt")
	if err != nil {
		return nil, fmt.Errorf("Internal sever error %e", err)
	}
	shadowbyte, err := os.ReadFile("banners/shadow.txt")
	if err != nil {
		return nil, fmt.Errorf("Internal sever error %e", err)
	}
	thinkertoybyte, err := os.ReadFile("banners/thinkertoy.txt")
	if err != nil {
		return nil, fmt.Errorf("Internal sever error %e", err)
	}
	standard2D := renderASCIIto2D(standardbyte)
	shadow2D := renderASCIIto2D(shadowbyte)
	thinkertoy2D := renderASCIIto2D(thinkertoybyte)
	return &ascii_Table{}, nil
}

func renderASCIIto2D(banner []byte) [][]string {
	bannerdata := string(banner)[1:]
	ascii_lines := strings.Split(bannerdata, "\n\n")
	asciiTable := make([][]string, 95)
	for i := range ascii_lines {
		asciiTable[i] = strings.Split(ascii_lines[i], "\n")
	}
	return asciiTable
}
