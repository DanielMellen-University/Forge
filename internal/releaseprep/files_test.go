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

func TestCheckoutDocsRejectSymlinkedParentAndLeaf(t *testing.T) {
	checkoutDir := t.TempDir()
	external := t.TempDir()
	decoy := filepath.Join(external, "REFERENCE.md")
	if err := os.WriteFile(decoy, []byte("synthetic decoy"), 0o644); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(checkoutDir, "docs")
	if err := os.Symlink(external, alias); err != nil {
		t.Skipf("directory symlinks unavailable: %v", err)
	}
	rooted, err := os.OpenRoot(checkoutDir)
	if err != nil {
		t.Fatal(err)
	}
	defer rooted.Close()
	if got, err := readCheckoutDoc(rooted, "docs/REFERENCE.md"); err == nil ||
		got != nil || !strings.Contains(err.Error(), "regular checkout directories") {
		t.Fatalf("symlink parent accepted: %q %v", got, err)
	}
	if err := os.Remove(alias); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(alias, 0o755); err != nil {
		t.Fatal(err)
	}
	leaf := filepath.Join(alias, "REFERENCE.md")
	if err := os.Symlink(decoy, leaf); err != nil {
		t.Skipf("file symlinks unavailable: %v", err)
	}
	if got, err := readCheckoutDoc(rooted, "docs/REFERENCE.md"); err == nil || got != nil {
		t.Fatalf("symlink leaf accepted: %q %v", got, err)
	}
	if _, err := readCheckoutDoc(rooted, "../REFERENCE.md"); err == nil {
		t.Fatal("accepted checkout escape")
	}
	if err := os.Remove(leaf); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(leaf, []byte("checked-in fixture"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := readCheckoutDoc(rooted, "docs/REFERENCE.md"); err != nil || string(got) != "checked-in fixture" {
		t.Fatalf("regular checkout document rejected: %q %v", got, err)
	}
}
