package build

import "fmt"

// BuildAsciiMap builds a map where each rune (ASCII character)
// maps to its 9-line ASCII art representation.
func BuildAsciiMap(s []string) (map[rune][]string, error) {
	// Each printable ASCII char (95 chars) requires 9 lines.
	required := 9 * 95

	// Validate that the banner slice contains enough lines.
	if len(s) < required {
		return nil, fmt.Errorf("invalid banner file: expected at least %d lines, got %d", required, len(s))
	}

	// Create the map to store ASCII art blocks.
	m := make(map[rune][]string)

	// Loop through printable ASCII characters (32 to 126).
	for i := 32; i < 127; i++ {
		// Calculate the start and end lines for each character.
		start := ((i - 32) * 9) + 1
		end := start + 8

		// Assign the 9-line block to the rune.
		m[rune(i)] = s[start:end]
	}

	return m, nil
}
