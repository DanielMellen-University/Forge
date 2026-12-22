package buildfile

import (
	"fmt"
	"os"
)

// Parse reads a build file from src. name is used in error locations.
// Parse checks syntax only; Validate checks the contents.
func Parse(name string, src []byte) (*File, error) {
	return parse(name, string(src))
}

// Load reads and parses the build file at path.
func Load(path string) (*File, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read build file: %w", err)
	}
	return Parse(path, src)
}
