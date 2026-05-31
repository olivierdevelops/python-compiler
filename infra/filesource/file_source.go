// Package filesource is a raw adapter to the filesystem. It reads a file's
// bytes and nothing more — no knowledge of the system's types.
package filesource

import "os"

// Read returns the contents of the file at path.
func Read(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
