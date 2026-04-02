package print

import (
	"ascii-art-color/build"
	"fmt"
)

func PrintAscii(wordSlice []string, asciiSlice []string) {

	value, err := build.BuildAsciiMap(asciiSlice)
	if err != nil {
		fmt.Println(err)
		return
	}

	for _, word := range wordSlice {
		if word == "" {
			fmt.Println()
			continue
		}
		for i := 0; i < 8; i++ {
			for _, w := range word {
				fmt.Print(value[w][i])
			}
			fmt.Println()
		}
	}
}
