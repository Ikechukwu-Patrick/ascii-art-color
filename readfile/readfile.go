package readfile

import "os"

// Read reads the entire content of a file and returns it as a string.
func Read(f string) (string, error) {

	// Read the file into memory.
	file, err := os.ReadFile(f)
	if err != nil {
		// Return empty string and the error if reading fails.
		return "", err
	}

	// Convert byte slice to string and return.
	return string(file), nil
}
