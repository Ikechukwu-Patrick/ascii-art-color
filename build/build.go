package build

import "fmt"

func BuildAsciiMap(s []string) (map[rune][]string, error) {
	required := 9 * 95

	if len(s) < required {
		return nil, fmt.Errorf("invalid banner file: expected at least %d lines, got %d", required, len(s))
	}
	m := make(map[rune][]string)
	for i := 32; i < 127; i++ {
		start := ((int(i) - 32) * 9) + 1
		end := start + 8
		m[rune(i)] = s[start:end]
	}

	return m, nil
}
