package main

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestCollectSortsAndNormalizesNestedText(t *testing.T) {
	source := fstest.MapFS{
		"z.txt":        &fstest.MapFile{Data: []byte("last\r\n")},
		"nested/a.txt": &fstest.MapFile{Data: []byte("first\n")},
		"ignore.bin":   &fstest.MapFile{Data: []byte("not copied")},
	}
	got, err := collect(source, "debug")
	if err != nil || got != "Edition: debug\nnested/a.txt: first\nz.txt: last\n" {
		t.Fatalf("report=%q err=%v", got, err)
	}
}

func TestJoinKeepsDeclaredFragmentOrder(t *testing.T) {
	dir := t.TempDir()
	left, right := filepath.Join(dir, "red"), filepath.Join(dir, "blue")
	if err := os.WriteFile(left, []byte("red\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(right, []byte("blue\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := join(left, right)
	if err != nil || got != "Forge pipeline report\n\nred\n\nblue\n\n" {
		t.Fatalf("report=%q err=%v", got, err)
	}
}
