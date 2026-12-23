package main

import (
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
