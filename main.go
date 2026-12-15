package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	// 1. Check that exactly 2 file names were given
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "Usage: go run . <input> <output>")
		os.Exit(1)
	}

	// 2. Refuse to use the same file for input and output
	if os.Args[1] == os.Args[2] {
		fmt.Fprintln(os.Stderr, "Error: input and output must be different files")
		os.Exit(1)
	}

	// 3. Read the input file
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	// 4. Turn the bytes into text (the correction will go here later)
	result := string(data)

	// 5. Write the output file
	err = os.WriteFile(os.Args[2], []byte(result), 0644)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

// Capitalize first letter of a word
// (cap)
func capitalize(word string) string {
	if word == "" {
		return word // an empty word would crash on word[:1]
	}
	return strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
}

// processText corrects the whole text, line by line.
func processText(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = processLine(line)
	}
	return strings.Join(lines, "\n")
}

// processLine corrects one line.
func processLine(line string) string {
	words := strings.Fields(line)
	return strings.Join(words, " ")
}
