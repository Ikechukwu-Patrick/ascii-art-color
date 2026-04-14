package main

import (
	"ascii-art-color/build"
	"ascii-art-color/color"
	"ascii-art-color/line"
	"ascii-art-color/readfile"
	"fmt"
	"os"
	"strings"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . [OPTION] [STRING]")
		return
	}

	var text string
	var substrings []string
	var colors []string

	// Parse color flag
	if strings.HasPrefix(os.Args[1], "--color=") {

		// Get colors
		colorNames := strings.Split(strings.TrimPrefix(os.Args[1], "--color="), ",")

		for _, name := range colorNames {
			colors = append(colors, getColorCode(name))
		}

		// Collect substrings
		i := 2
		for ; i < len(os.Args)-1; i++ {
			if strings.HasPrefix(os.Args[i], "--substr="){
				substrings = append(substrings, strings.TrimPrefix(os.Args[i], "--substr="))

			}else {
				substrings = append(substrings, os.Args[i])
			}
		}

		if len(substrings) == 1 && strings.ContainsAny(substrings[0], ",") {
			substrings = strings.Split(substrings[0], ",")
			fmt.Println(substrings)
		}
		
		// Last argument is text
		text = os.Args[len(os.Args)-1]

		// If no substring → color whole text
		if len(substrings) == 0 {
			substrings = []string{text}
		}

		// Validation
		if len(colors) != len(substrings) {
			fmt.Println("Error: number of colors must match number of substrings.")
			return
		}

	} else {
		text = os.Args[1]
	}

	// Handle \n
	wordSliced := line.HandleNewLine(text)

	// Read banner file
	asciiData, err := readfile.Read("standard.txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	asciiSlice := strings.Split(asciiData, "\n")

	// Build ASCII map
	banner, err := build.BuildAsciiMap(asciiSlice)
	if err != nil {
		fmt.Println(err)
		return
	}

	// Precompute lowercase substrings (performance)
	lowerSubs := []string{}
	for _, sub := range substrings {
		lowerSubs = append(lowerSubs, strings.ToLower(sub))
	}

	// Process each line separately
	for _, word := range wordSliced {

		if word == "" {
			fmt.Println()
			continue
		}

		result := color.ColorSubstringsASCII(
			word,
			substrings,
			lowerSubs,
			colors,
			banner,
		)

		for _, line := range result {
			fmt.Println(line)
		}
	}
}

// Convert color name → ANSI
func getColorCode(name string) string {
	switch strings.ToLower(name) {
	case "red":
		return "\033[31m"
	case "green":
		return "\033[32m"
	case "yellow":
		return "\033[33m"
	case "blue":
		return "\033[34m"
	case "magenta":
		return "\033[35m"
	case "cyan":
		return "\033[36m"
	default:
		return ""
	}
}
