package line

import "strings"

func HandleNewLine(words string) []string {
	// Return nil if the input is empty.
	if words == "" {
		return nil
	}

	// Convert the literal "\n" into an actual newline character.
	words = strings.ReplaceAll(words, "\\n", "\n")

	// Split the string into lines.
	wordSliced := strings.Split(words, "\n")

	// If the string contains only newline characters,
	// remove the trailing empty slice element.
	if strings.ReplaceAll(words, "\n", "") == "" {
		wordSliced = wordSliced[:len(wordSliced)-1]
	}

	return wordSliced
}
