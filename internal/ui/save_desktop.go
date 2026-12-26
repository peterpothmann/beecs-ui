//go:build !js

package ui

import (
	"os"
	"path/filepath"
)

// saveFile writes the file to the working directory and returns its path.
func saveFile(name string, content []byte) (string, error) {
	if err := os.WriteFile(name, content, 0o644); err != nil {
		return "", err
	}
	if abs, err := filepath.Abs(name); err == nil {
		return abs, nil
	}
	return name, nil
}
