package print

import (
	"ascii-art-color/build"
	"fmt"
)

// PrintAscii prints each word in its ASCII art representation.
func PrintAscii(wordSlice []string, asciiSlice []string) {

	// Build the ASCII art map from the banner file.
	value, err := build.BuildAsciiMap(asciiSlice)
	if err != nil {
		fmt.Println(err)
		return
	}

	// Loop through each word provided.
	for _, word := range wordSlice {

		// If the word is empty, print a blank line (newline).
		if word == "" {
			fmt.Println()
			continue
		}

		// Each ASCII character has 8 visible lines.
		for i := 0; i < 8; i++ {

			// Print each character's i-th ASCII line.
			for _, w := range word {
				fmt.Print(value[w][i])
			}

			// Move to the next line after each assembled ASCII row.
			fmt.Println()
		}
	}
}
