package charts

import (
	"os"
	"path/filepath"
)

// ReadFile gives what a file holds, the data as well as a picture.
func ReadFile(path string) ([]byte, error) { return os.ReadFile(filepath.FromSlash(path)) }

// WriteFile writes a file, and makes its folder first.
func WriteFile(path string, text []byte) error {
	path = filepath.FromSlash(path)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, text, 0o644)
}
