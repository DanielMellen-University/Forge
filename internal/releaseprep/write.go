package releaseprep

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// WriteCandidate creates a ZIP and its SHA-256 sidecar in an existing
// local directory. Existing outputs are never replaced.
func WriteCandidate(dir string, target Target, payload Payload) (string, string, error) {
	name, err := target.ArchiveName()
	if err != nil {
		return "", "", err
	}
	if err := VerifyExecutable(target, payload.Binary); err != nil {
		return "", "", err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return "", "", err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", "", fmt.Errorf("choose an existing local directory for release output")
	}
	var zip bytes.Buffer
	if err := WriteZIP(&zip, target, payload); err != nil {
		return "", "", err
	}
	archivePath := filepath.Join(dir, name)
	checksumPath := archivePath + ".sha256"
	if err := writeExclusive(archivePath, zip.Bytes()); err != nil {
		return "", "", err
	}
	checksum := fmt.Appendf(nil, "%x  %s\n", sha256.Sum256(zip.Bytes()), name)
	if err := writeExclusive(checksumPath, checksum); err != nil {
		if rollback := os.Remove(archivePath); rollback != nil {
			return archivePath, "", fmt.Errorf("could not finish candidate: %v (could not remove partial pair: %v)", err, rollback)
		}
		return "", "", err
	}
	return archivePath, checksumPath, nil
}

func writeExclusive(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	n, err := file.Write(data)
	closeErr := file.Close()
	if err == nil && n != len(data) {
		err = io.ErrShortWrite
	}
	if err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(path)
	}
	return err
}
