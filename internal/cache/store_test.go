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

func TestRestoreMisses(t *testing.T) {
	dir := t.TempDir()
	if restored, err := Restore(dir, "nope", []string{"bin/app"}); restored || err != nil {
		t.Fatalf("missing entry: restored %v, err %v", restored, err)
	}
	write(t, dir, "bin/app", "binary")
	if _, err := Store(dir, "k1", "app", []string{"bin/app"}); err != nil {
		t.Fatal(err)
	}
	// Different declared outputs miss.
	if restored, _ := Restore(dir, "k1", []string{"bin/other"}); restored {
		t.Fatal("restored for different outputs")
	}
	// A damaged stored file misses instead of restoring bad contents.
	blob := filepath.Join(Dir(dir), "k1", "0")
	if err := os.WriteFile(blob, []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	os.Remove(filepath.Join(dir, "bin", "app"))
	if restored, err := Restore(dir, "k1", []string{"bin/app"}); restored || err != nil {
		t.Fatalf("damaged entry: restored %v, err %v", restored, err)
	}
}

func TestStoreSkipsMissingOutputs(t *testing.T) {
	dir := t.TempDir()
	stored, err := Store(dir, "k2", "app", []string{"bin/app"})
	if err != nil || stored {
		t.Fatalf("stored %v, err %v", stored, err)
	}
	if Has(dir, "k2") {
		t.Fatal("entry created for a missing output")
	}
	if stored, err := Store(dir, "k3", "app", nil); err != nil || stored {
		t.Fatalf("no outputs: stored %v, err %v", stored, err)
	}
}
