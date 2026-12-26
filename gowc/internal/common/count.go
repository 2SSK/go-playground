package common

import (
	"unicode"
	"unicode/utf8"
)

type Stats struct {
	Lines int
	Words int
	Bytes int
	Runes int
}

// Count runs all 4 counters and returns them in a Stats struct.
func Count(data string) Stats {
	return Stats{
		Lines: CountLines(data),
		Words: CountWords(data),
		Bytes: CountBytes(data),
		Runes: CountRunes(data),
	}
}

func CountBytes(data string) int {
	return len(data)
}

func CountRunes(data string) int {
	return utf8.RuneCountInString(data)
}

func CountLines(data string) int {
	lines := 0
	for _, r := range data {
		if r == '\n' {
			lines++
		}
	}
	return lines
}

func CountWords(data string) int {
	words := 0
	inWord := false

	for _, r := range data {
		if unicode.IsSpace(r) {
			inWord = false
		} else if !inWord {
			words++
			inWord = true
		}
	}
	return words
}
