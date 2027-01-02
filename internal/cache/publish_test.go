package cache

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestFailedRepairPublishLeavesNoRestorableEntry(t *testing.T) {
	if !entryLocksSupported {
		t.Skip("cross-process repair lock unavailable")
	}
	dir := t.TempDir()
	const key = "failed-publish"
	paths := []string{"out"}
	write(t, dir, "out", "initial")
	if stored, err := Store(dir, key, "app", paths); !stored || err != nil {
		t.Fatalf("initial store: stored %v, err %v", stored, err)
	}
	entry := entryDir(dir, key)
	write(t, entry, "0", "damaged")
	write(t, dir, "out", "rebuilt")
	m, ready, err := outputManifest(dir, "app", paths)
	if err != nil || !ready {
		t.Fatalf("manifest: ready %v, err %v", ready, err)
	}
	staged, err := stageEntry(dir, Dir(dir), m)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(staged) })
	unlock, err := lockEntry(dir, key)
	if err != nil {
		t.Fatal(err)
	}
	_, status, err := inspectEntry(entry, paths)
	if err != nil || status != entryDamaged {
		unlock()
		t.Fatalf("entry before repair: status %v, err %v", status, err)
	}
	failure := errors.New("synthetic cache publication failure")
	stored, err := publishEntry(Dir(dir), entry, staged, paths, status, func(src, dst string) error {
		if src == staged {
			return failure
		}
		return os.Rename(src, dst)
	})
	unlock()
	if stored || !errors.Is(err, failure) {
		t.Fatalf("failed repair: stored %v, err %v", stored, err)
	}
	if _, err := os.Lstat(entry); !os.IsNotExist(err) {
		t.Fatalf("failed repair left a canonical entry: %v", err)
	}
	if err := os.Remove(filepath.Join(dir, "out")); err != nil {
		t.Fatal(err)
	}
	if restored, err := Restore(dir, key, paths); restored || err != nil {
		t.Fatalf("failed repair is not a clean miss: restored %v, err %v", restored, err)
	}
	left, err := filepath.Glob(filepath.Join(Dir(dir), repairPrefix+"*"))
	if err != nil || len(left) != 0 {
		t.Fatalf("repair quarantine not cleaned: %v, err %v", left, err)
	}
}

func TestFailedStagingPreservesDamagedEntry(t *testing.T) {
	dir := t.TempDir()
	const key = "failed-stage"
	paths := []string{"out"}
	write(t, dir, "out", "output")
	if stored, err := Store(dir, key, "app", paths); !stored || err != nil {
		t.Fatalf("initial store: stored %v, err %v", stored, err)
	}
	entry := entryDir(dir, key)
	metadata := read(t, entry, manifestName)
	write(t, entry, "0", "damaged")
	m, ready, err := outputManifest(dir, "app", paths)
	if err != nil || !ready {
		t.Fatalf("manifest: ready %v, err %v", ready, err)
	}
	// The source disappears after inspection but before the staging copy.
	if err := os.Remove(filepath.Join(dir, "out")); err != nil {
		t.Fatal(err)
	}
	if staged, err := stageEntry(dir, Dir(dir), m); staged != "" || !os.IsNotExist(err) {
		t.Fatalf("failed staging: path %q, err %v", staged, err)
	}
	if read(t, entry, manifestName) != metadata || read(t, entry, "0") != "damaged" {
		t.Fatal("failure during staging mutated the old entry")
	}
	left, err := filepath.Glob(filepath.Join(Dir(dir), stagePrefix+"*"))
	if err != nil || len(left) != 0 {
		t.Fatalf("failed staging left files: %v, err %v", left, err)
	}
}
