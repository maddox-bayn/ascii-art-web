package ascii

import (
	"fmt"
	"os"
	"strings"
)

// asciiTable for preloaded banner content as 2D
var Ascii_table map[string][][]string

// helper fuction to render banner content into 2D slice
func renderASCIIto2D(banner []byte) [][]string {
	bannerdata := string(banner)[1:]
	ascii_lines := strings.Split(bannerdata, "\n\n")
	asciiTable := make([][]string, 95)
	for i := range ascii_lines {
		asciiTable[i] = strings.Split(ascii_lines[i], "\n")
	}
	return asciiTable
}

// function for preloading each of the banner file into memory at start of the program 
func PreloadBanner() error {
	standardbyte, err := os.ReadFile("banners/standard.txt")
	if err != nil {
		return fmt.Errorf("Internal sever error %e", err)
	}
	shadowbyte, err := os.ReadFile("banners/shadow.txt")
	if err != nil {
		return fmt.Errorf("Internal sever error %e", err)
	}
	thinkertoybyte, err := os.ReadFile("banners/thinkertoy.txt")
	if err != nil {
		return fmt.Errorf("Internal sever error %e", err)
	}
	standard2D := renderASCIIto2D(standardbyte)
	shadow2D := renderASCIIto2D(shadowbyte)
	thinkertoy2D := renderASCIIto2D(thinkertoybyte)
	Ascii_table = map[string][][]string{"standard": standard2D, "shadow": shadow2D, "thinkertoy": thinkertoy2D}
	return nil
}
