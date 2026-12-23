package releaseprep

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
)

const (
	maxBinary   = 64 << 20
	maxDocument = 1 << 20
)

func readRegular(path string, limit int64) ([]byte, error) {
	return readOpenedRegular(path, limit, os.Lstat, os.Open)
}

func readOpenedRegular(path string, limit int64, stat func(string) (fs.FileInfo, error),
	open func(string) (*os.File, error)) ([]byte, error) {
	prior, err := stat(path)
	if err != nil {
		return nil, err
	}
	if !prior.Mode().IsRegular() || prior.Size() <= 0 || prior.Size() > limit {
		return nil, fmt.Errorf("%q must be a nonempty regular file of at most %d bytes", path, limit)
	}
	file, err := open(path)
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

// Open each directory relative to an anchored checkout. Lstat rejects
// symlink/junction components; rooted opens prevent escape even if the
// tree is replaced between the inspection and the open.
func readCheckoutDoc(checkout *os.Root, path string) ([]byte, error) {
	if !fs.ValidPath(path) || path == "." {
		return nil, fmt.Errorf("invalid checkout document path")
	}
	parts := strings.Split(path, "/")
	root := checkout
	for _, component := range parts[:len(parts)-1] {
		prior, err := root.Lstat(component)
		if err != nil {
			return nil, err
		}
		if !prior.IsDir() || prior.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("release doc %q must use regular checkout directories", path)
		}
		next, err := root.OpenRoot(component)
		if err != nil {
			return nil, err
		}
		defer next.Close()
		current, err := next.Stat(".")
		if err != nil {
			return nil, err
		}
		if !os.SameFile(prior, current) {
			return nil, fmt.Errorf("release doc %q directory changed while opening it", path)
		}
		root = next
	}
	return readOpenedRegular(parts[len(parts)-1], maxDocument, root.Lstat, root.Open)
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
	checkout, err := os.OpenRoot(root)
	if err != nil {
		return Payload{}, err
	}
	defer checkout.Close()
	payload := Payload{Binary: binary}
	for _, doc := range []struct {
		name string
		data *[]byte
	}{
		{"README.md", &payload.Readme}, {"LICENSE", &payload.License}, {"CHANGELOG.md", &payload.Changelog},
		{"docs/REFERENCE.md", &payload.Reference},
	} {
		*doc.data, err = readCheckoutDoc(checkout, doc.name)
		if err != nil {
			return Payload{}, err
		}
	}
	return payload, nil
}
