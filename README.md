# ascii-art-color

The overview of ASCII-ART-COLOR

This project converts text into ASCII art and applies colors to specific substrings using Go.

The Objectives bellow:

1. Render text as ASCII art (8 lines per character)
2. Apply color to selected substrings
3. Support case-insensitive matching
4. Practice Go concepts like slice, maps, loops and string manipulation

. How it works below:

1. Loop through the input text
2. Check if a substring starts at the current position
3. If matched --> render ASCII with color
4. If not --> render normal ASCII
5. Build output line by line (8 lines total)

The key concepts below:

. String slicing: text[i:i+len(sub)]
. Character handling: rune(text[i])
. ASCII mapping: map[rune][]string
. ANSI colors: e.g. \033[31m (red), \033[0m (reset)

. The project structure below:

ascii-art-color/

|--> build/
|--> color/
|--> line/
|--> print/
|--> readfile/
|-- main.go

. Team Workflow bellow:

. Worked on seperate branches
. Create Pull Requests
. Review each other's code before merging to main

. The overall outcome of this project is:

Learn how to transform text into styled terminal output using Go.
