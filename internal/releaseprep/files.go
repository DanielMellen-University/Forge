package releaseprep

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const (
	maxBinary   = 64 << 20
	maxDocument = 1 << 20
)

func readRegular(path string, limit int64) ([]byte, error) {
	prior, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !prior.Mode().IsRegular() || prior.Size() <= 0 || prior.Size() > limit {
		return nil, fmt.Errorf("%q must be a nonempty regular file of at most %d bytes", path, limit)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	current, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !current.Mode().IsRegular() || !os.SameFile(prior, current) {
		return nil, fmt.Errorf("release input %q changed while opening it", path)
	}
	bytes, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, err
	}
	if len(bytes) == 0 || int64(len(bytes)) > limit {
		return nil, fmt.Errorf("release input %q changed size while reading it", path)
	}
	return bytes, nil
}

// Load reads and validates the selected local executable and only the
// named release documents from root.
func Load(root, binaryPath string, target Target) (Payload, error) {
	if err := target.validate(); err != nil {
		return Payload{}, err
	}
	binary, err := readRegular(binaryPath, maxBinary)
	if err != nil {
		return Payload{}, err
	}
	if err := VerifyExecutable(target, binary); err != nil {
		return Payload{}, err
	}
	payload := Payload{Binary: binary}
	for _, doc := range []struct {
		name string
		data *[]byte
	}{
		{"README.md", &payload.Readme}, {"LICENSE", &payload.License}, {"CHANGELOG.md", &payload.Changelog},
		{"docs/REFERENCE.md", &payload.Reference},
	} {
		*doc.data, err = readRegular(filepath.Join(root, filepath.FromSlash(doc.name)), maxDocument)
		if err != nil {
			return Payload{}, err
		}
	}
	return payload, nil
}
