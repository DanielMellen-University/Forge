package state

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestHashFileKnownValue(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "a.txt", "abc")
	got, err := HashFile(dir, "a.txt")
	if err != nil {
		t.Fatal(err)
	}
	// SHA-256 of "abc".
	want := "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestHashFileEmpty(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "empty", "")
	got, err := HashFile(dir, "empty")
	if err != nil {
		t.Fatal(err)
	}
	if got != "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855" {
		t.Fatalf("got %s", got)
	}
}

func TestHashFileSameSecondEdit(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "a.txt", "one")
	before, _ := HashFile(dir, "a.txt")
	write(t, dir, "a.txt", "two")
	// Give both writes the same modification time, as a fast edit can.
	stamp := time.Unix(1700000000, 0)
	if err := os.Chtimes(filepath.Join(dir, "a.txt"), stamp, stamp); err != nil {
		t.Fatal(err)
	}
	after, _ := HashFile(dir, "a.txt")
	if before == after {
		t.Fatal("content change not detected")
	}
}

func TestHashFileIgnoresModTime(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "a.txt", "same")
	before, _ := HashFile(dir, "a.txt")
	stamp := time.Unix(1800000000, 0)
	if err := os.Chtimes(filepath.Join(dir, "a.txt"), stamp, stamp); err != nil {
		t.Fatal(err)
	}
	after, _ := HashFile(dir, "a.txt")
	if before != after {
		t.Fatal("hash changed with modification time only")
	}
}

func TestHashFileMissing(t *testing.T) {
	got, err := HashFile(t.TempDir(), "nope.txt")
	if err != nil || got != Missing {
		t.Fatalf("got %q, err %v", got, err)
	}
}

func TestHashFileDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := HashFile(dir, "sub")
	if err == nil || !strings.Contains(err.Error(), "sub: is a directory") {
		t.Fatalf("err %v", err)
	}
}
