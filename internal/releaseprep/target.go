// Package releaseprep builds local candidate archives; it never publishes them.
package releaseprep

import (
	"fmt"

	"github.com/DanielMellen-University/Forge/internal/version"
)

// Target describes one of the release's supported package targets.
type Target struct {
	OS, Arch string
}

func (t Target) validate() error {
	if (t.OS != "linux" && t.OS != "windows") || t.Arch != "amd64" {
		return fmt.Errorf("unsupported release target: choose linux/amd64 or windows/amd64")
	}
	return nil
}

// BinaryName returns the executable name inside a target's archive.
func (t Target) BinaryName() (string, error) {
	if err := t.validate(); err != nil {
		return "", err
	}
	if t.OS == "windows" {
		return "forge.exe", nil
	}
	return "forge", nil
}

// ArchiveName returns the versioned, platform-specific path component.
func (t Target) ArchiveName() (string, error) {
	if err := t.validate(); err != nil {
		return "", err
	}
	return fmt.Sprintf("forge_%s_%s_%s.zip", version.Current, t.OS, t.Arch), nil
}
