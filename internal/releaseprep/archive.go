package releaseprep

import (
	"archive/zip"
	"fmt"
	"io"
	"time"
)

var archiveEpoch = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)

// WriteBinaryZIP serializes the target binary with stable metadata. The
// source is local and supplied by the caller; nothing is uploaded.
func WriteBinaryZIP(out io.Writer, target Target, binary []byte) error {
	name, err := target.BinaryName()
	if err != nil {
		return err
	}
	if len(binary) == 0 {
		return fmt.Errorf("release binary is empty")
	}
	archive := zip.NewWriter(out)
	header := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: archiveEpoch}
	header.SetMode(0o755)
	entry, err := archive.CreateHeader(header)
	if err != nil {
		return err
	}
	if _, err := entry.Write(binary); err != nil {
		return err
	}
	return archive.Close()
}
