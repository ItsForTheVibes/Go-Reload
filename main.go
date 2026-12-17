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

	// 4. Correct the text
	result := processText(string(data))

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
	words = applyMarkers(words)
	return strings.Join(words, " ")
}

// applyMarkers runs the markers on the words before them, then removes the markers.
func applyMarkers(words []string) []string {
	var result []string
	for _, word := range words {
		name := markerName(word)
		if name == "" {
			result = append(result, word)
			continue
		}
		if len(result) > 0 {
			last := len(result) - 1
			result[last] = changeCase(result[last], name)
		}
	}
	return result
}

// markerName returns the name of a marker like "(up)", or "" if word is not a marker.
func markerName(word string) string {
	if !strings.HasPrefix(word, "(") || !strings.HasSuffix(word, ")") {
		return ""
	}
	name := strings.TrimSuffix(strings.TrimPrefix(word, "("), ")")
	switch name {
	case "up", "low", "cap":
		return name
	}
	return ""
}

// changeCase applies up, low or cap to one word.
func changeCase(word, name string) string {
	switch name {
	case "up":
		return strings.ToUpper(word)
	case "low":
		return strings.ToLower(word)
	case "cap":
		return capitalize(word)
	}
	return word
}
