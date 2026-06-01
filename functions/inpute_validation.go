package functions

import (
	"net/http"
	"strings"
)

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

func ValidateInput(w http.ResponseWriter, input string) bool {
	if input == "" {
		http.Error(w, "filed should not be empty", http.StatusBadRequest)
		return false
	}
	if !ValideInput(input) {
		http.Error(w, "400 | Bad Request: Invalid Input. Input must be printable ascii-character in range 32-126", http.StatusBadRequest)
		return false
	}
	return true
}