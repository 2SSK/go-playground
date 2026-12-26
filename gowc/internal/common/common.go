package common

import (
	"io"
)

const maxInputSize = 10 * 1024 * 1024 // 10 MB

func ReadInput(r io.Reader) (string, error) {
	limited := io.LimitReader(r, maxInputSize)
	data, err := io.ReadAll(limited)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func ProcessReader(r io.Reader) (Stats, error) {
	data, err := ReadInput(r)
	if err != nil {
		return Stats{}, err
	}
	return Count(data), nil
}
