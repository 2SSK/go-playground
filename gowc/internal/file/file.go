// Package to read the file
package file

import (
	"errors"
	"fmt"
	"gowc/internal/common"
	"os"
)

func Open(path string) (*os.File, error) {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%s does not exist", path)
		}
		return nil, err
	}
	if info.IsDir() {

		return nil, fmt.Errorf("%s is a directory", path)
	}
	return os.Open(path)
}

func ProcessFile(path string) (common.Stats, error) {
	f, err := Open(path)
	if err != nil {
		return common.Stats{}, err
	}
	defer f.Close() // Closes immediately when this file finishes

	return common.ProcessReader(f)
}
