package readfile

import "os"

func Read(f string) (string, error) {
	file, err := os.ReadFile(f)

	if err != nil {
		return "", err
	}
	return string(file), nil
}
