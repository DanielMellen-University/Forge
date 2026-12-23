package cache

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStoreAndRestore(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "bin/app", "binary")
	write(t, dir, "bin/app.txt", "notes")
	key := "abc123"
	stored, err := Store(dir, key, "app", []string{"bin/app.txt", "bin/app"})
	if err != nil || !stored {
		t.Fatalf("stored %v, err %v", stored, err)
	}
	if !Has(dir, key) {
		t.Fatal("entry missing after store")
	}
	os.RemoveAll(filepath.Join(dir, "bin"))
	restored, err := Restore(dir, key, []string{"bin/app", "bin/app.txt"})
	if err != nil || !restored {
		t.Fatalf("restored %v, err %v", restored, err)
	}
	if read(t, dir, "bin/app") != "binary" || read(t, dir, "bin/app.txt") != "notes" {
		t.Fatal("restored contents differ")
	}
}
