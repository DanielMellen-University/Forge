package releaseprep

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadReleaseInputRequiresBoundedRegularFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "fixture")
	if err := os.WriteFile(file, []byte("fixture"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readRegular(dir, 12); err == nil {
		t.Fatal("accepted directory")
	}
	if _, err := readRegular(file, 4); err == nil || !strings.Contains(err.Error(), "at most") {
		t.Fatalf("expected oversize rejection: %v", err)
	}
	if got, err := readRegular(file, 7); err != nil || string(got) != "fixture" {
		t.Fatalf("input=%q err=%v", got, err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(file, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := readRegular(link, 12); err == nil {
		t.Fatal("accepted symbolic link")
	}
}
