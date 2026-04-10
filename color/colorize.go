package color

import "strings"

func ColorSubstringsASCII(
	text string,
	substrings []string,
	lowerSubs []string,
	colors []string,
	banner map[rune][]string,
) []string {

	result := make([]string, 8)
	reset := "\033[0m"

	lowerText := strings.ToLower(text)

	for i := 0; i < len(text); {

		matchIndex := findMatch(lowerText, lowerSubs, i)

		if matchIndex != -1 {
			length := len(substrings[matchIndex])
			colorCode := colors[matchIndex]

			for j := 0; j < length; j++ {
				ch := rune(text[i+j])
				asciiChar := getASCIIChar(ch, banner)

				for line := 0; line < 8; line++ {
					result[line] += colorCode + asciiChar[line] + reset
				}
			}

			i += length
		} else {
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

// Find longest matching substring
func findMatch(text string, substrings []string, i int) int {
	longestIndex := -1
	longestLength := 0

	for index, sub := range substrings {
		if i+len(sub) <= len(text) && text[i:i+len(sub)] == sub {
			if len(sub) > longestLength {
				longestLength = len(sub)
				longestIndex = index
			}
		}
	}
	return longestIndex
}

// Safe ASCII fetch
func getASCIIChar(ch rune, banner map[rune][]string) []string {
	if ascii, ok := banner[ch]; ok {
		return ascii
	}
	return banner[' ']
}