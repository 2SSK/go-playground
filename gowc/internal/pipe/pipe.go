// Package for piped data
package pipe

import "os"

// Check if something is piped or not
func IsPiped() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) == 0
}
