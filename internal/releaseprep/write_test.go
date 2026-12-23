package releaseprep

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExclusiveOutputDoesNotOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "candidate.zip")
	if err := writeExclusive(path, []byte("original")); err != nil {
		t.Fatal(err)
	}
	if err := writeExclusive(path, []byte("replacement")); err == nil {
		t.Fatal("overwrote existing file")
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "original" {
		t.Fatalf("got %q err %v", got, err)
	}
}
