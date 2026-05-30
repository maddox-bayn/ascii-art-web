package functions

import "strings"

func ValideInput(input string) bool {
	input = strings.ReplaceAll(input, "\r", "")
	input = strings.ReplaceAll(input, "\n", "")
	for _, char := range input {
		if char < 32 || char > 126 {
			return false
		}
	}
	return true
}
