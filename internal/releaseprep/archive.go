package releaseprep

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"time"
)

var archiveEpoch = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)

// Payload contains the binary and the documents required for an offline install.
type Payload struct {
	Binary, Readme, License, Changelog, Reference []byte
}

// WriteZIP serializes the target's binary and documents in fixed order
// with reproducible metadata. It neither uploads nor executes inputs.
func WriteZIP(out io.Writer, target Target, payload Payload) error {
	name, err := target.BinaryName()
	if err != nil {
		return err
	}
	entries := []struct {
		name string
		data []byte
		mode fs.FileMode
	}{
		{"CHANGELOG.md", payload.Changelog, 0o644},
		{"LICENSE", payload.License, 0o644},
		{"README.md", payload.Readme, 0o644},
		{"docs/REFERENCE.md", payload.Reference, 0o644},
		{name, payload.Binary, 0o755},
	}
	for _, entry := range entries {
		if len(entry.data) == 0 {
			return fmt.Errorf("missing or empty release input %s", entry.name)
		}
	}
	archive := zip.NewWriter(out)
	for _, entry := range entries {
		header := &zip.FileHeader{Name: entry.name, Method: zip.Deflate, Modified: archiveEpoch}
		header.SetMode(entry.mode)
		file, err := archive.CreateHeader(header)
		if err != nil {
			return err
		}
		if _, err := file.Write(entry.data); err != nil {
			return err
		}
	}
	return archive.Close()
}
