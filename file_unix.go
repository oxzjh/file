//go:build !windows
// +build !windows

package file

import "path/filepath"

func GetDrivers() ([]string, error) {
	return []string{"/"}, nil
}

func IsHidden(path string) bool {
	return filepath.Base(path)[0] == '.'
}

func IsSystem(path string) bool {
	return false
}

func IsHiddenOrSystem(path string) bool {
	return IsHidden(path)
}
