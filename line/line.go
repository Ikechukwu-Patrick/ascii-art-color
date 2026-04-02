package line

import "strings"

func HandleNewLine(words string) []string {
	if words == "" {
		return nil
	}

	words = strings.ReplaceAll(words, "\\n", "\n")
	wordSliced := strings.Split(words, "\n")

	if strings.ReplaceAll(words, "\n", "") == "" {
		wordSliced = wordSliced[:len(wordSliced)-1]
	}

	return wordSliced

}
