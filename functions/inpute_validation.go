package ascii

import (
	"net/http"
	"strings"
)
// helper func to check if input is within the range of printable standard ascii char from 32 to 126
func validInput(input string) bool {
	// remove newline or any browser formate line correct range 
	input = strings.ReplaceAll(input, "\r", "")
	input = strings.ReplaceAll(input, "\n", "")
	for _, char := range input {
		if char < 32 || char > 126 {
			return false
		}
	}
	return true
}
// function to validate input
func ValidateInput(w http.ResponseWriter, input string) bool {
	if input == "" {
		http.Error(w, "filed should not be empty", http.StatusBadRequest)
		return false
	}
	if len(input) > 1000 {
		http.Error(w, "413 | The input must contain under 1000 characters.", http.StatusRequestEntityTooLarge)
		return false
	}
	if !validInput(input) {
		http.Error(w, "400 | Bad Request: Invalid Input. Input must be printable ascii-character in range 32-126", http.StatusBadRequest)
		return false
	}
	return true
}
