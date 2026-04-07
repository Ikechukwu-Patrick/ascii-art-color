package color

import (
	"strings"
)

func ColorSubstringsASCII(
	text string,
	substrings []string,
	colors []string,
	banner map[rune][]string,
) []string{
	result := make([]string, 8)
	reset := "\033[0m"

	lowerText := strings.ToLower(text)

	for i := 0; i < len(text); {

		// Checking if any string matches here
		matchIndex := findMatch(lowerText, substrings, i)

		if matchIndex != -1 {
			length := len(substrings[matchIndex])
			colorCode := colors[matchIndex]

			// Applying color for each character in substring
			for j := 0; j < length; j++ {
				ch := rune(text[i+j])
				asciiChar := getASCIIChar(ch, banner)

				for line := 0; line < 8; line++ {
					result[line] += applyColor(asciiChar[line], colorCode, reset)
				}
			}

			i += length
		} else {
			// Normal character, no coloring
			ch := rune(text[i])
			asciiChar := getASCIIChar(ch, banner)

			for line := 0; line < 8; line++ {
				result[line] += asciiChar[line]
			}
			i++
		}
	}
	return result
}

// Helper and Sub functions below:

func findMatch(text string, substrings []string, i int) int {
	for index, sub := range substrings {
		if i+len(sub) <= len(text) && text[i:i+len(sub)] == strings.ToLower(sub){
			return index
		}
	}
	return -1
}

// Safe ASCII Getter function below:
func getASCIIChar(ch rune, banner map[rune][]string) []string {
	if ascii, ok := banner[ch]; ok {
		return ascii
	}
	return banner[' '] // falling back
}

// For Applying Colors
func applyColor(text, color, reset string) string {
	return color + text + reset
}