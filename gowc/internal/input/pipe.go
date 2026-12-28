package input

import "os"

// IsPiped reports whether stdin is connected to a pipe or redirected input.
func IsPiped() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}

	return (info.Mode() & os.ModeCharDevice) == 0
}
