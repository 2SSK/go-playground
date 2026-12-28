package counter

import (
	"io"
	"unicode"
	"unicode/utf8"
)

type Stats struct {
	Lines int
	Words int
	Bytes int
	Runes int
}

// Count calculates line, word, byte and rune counts.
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
			continue
		}

		if !inWord {
			words++
			inWord = true
		}
	}

	return words
}

// ProcessReader reads all input and calculates its statistics.
func ProcessReader(r io.Reader) (Stats, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return Stats{}, err
	}

	return Count(string(data)), nil
}
