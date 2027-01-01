package cache

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/DanielMellen-University/Forge/internal/state"
)

func injectReadOnlyLock(_, _ string) (func(), error) {
	return nil, classifyLockStorageError(&fs.PathError{Op: "mkdir", Path: "synthetic-locks", Err: fs.ErrPermission})
}

func TestRestoreVersionOneWithoutWritableLocks(t *testing.T) {
	dir := t.TempDir()
	entry := entryDir(dir, "readonly-v1")
	if err := os.MkdirAll(entry, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, entry, "0", "abc")
	const metadata = `{"version":1,"task":"app","outputs":[{"path":"bin/out","hash":"ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad","mode":420}]}`
	write(t, entry, manifestName, metadata)
	if restored, err := restoreWithLock(dir, "readonly-v1", []string{"bin/out"}, injectReadOnlyLock); !restored || err != nil {
		t.Fatalf("read-only restore: restored %v, err %v", restored, err)
	}
	if read(t, dir, "bin/out") != "abc" || read(t, entry, manifestName) != metadata || read(t, entry, "0") != "abc" {
		t.Fatal("restored the wrong bytes or touched the cache entry")
	}
	if _, err := os.Lstat(filepath.Join(dir, state.DirName, lockDirName)); !os.IsNotExist(err) {
		t.Fatalf("read-only fallback created lock storage: %v", err)
	}
}

func TestReadOnlyRestoreChangedBlobKeepsExistingOutputs(t *testing.T) {
	dir := t.TempDir()
	entry := entryDir(dir, "changing")
	write(t, dir, "a", "cached a")
	write(t, dir, "b", "cached b")
	if stored, err := Store(dir, "changing", "app", []string{"a", "b"}); !stored || err != nil {
		t.Fatalf("initial store: stored %v, err %v", stored, err)
	}
	write(t, dir, "a", "existing a")
	write(t, dir, "b", "existing b")
	// Hold a manifest snapshot, then change the later blob before copying.
	// A check-before-copy fallback would accept the stale first validation.
	m, ok, err := readEntryManifest(entry)
	if err != nil || !ok {
		t.Fatalf("read manifest: %v, %v", ok, err)
	}
	snapshot, err := os.OpenRoot(entry)
	if err != nil {
		t.Fatal(err)
	}
	defer snapshot.Close()
	write(t, entry, "1", "new generation b")
	if restored, err := restoreSnapshot(dir, snapshot, m); restored || err != nil {
		t.Fatalf("mixed generation must miss: restored %v, err %v", restored, err)
	}
	if read(t, dir, "a") != "existing a" || read(t, dir, "b") != "existing b" {
		t.Fatal("failed verification partially exposed a cached output")
	}
	left, err := filepath.Glob(filepath.Join(dir, ".forge-restore-*"))
	if err != nil || len(left) != 0 {
		t.Fatalf("read-only restore left temporary copies: %v, err %v", left, err)
	}
}

func TestRestoreUnrelatedLockFailureDoesNotFallback(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "a", "cached a")
	if stored, err := Store(dir, "lock-failure", "app", []string{"a"}); !stored || err != nil {
		t.Fatalf("initial store: stored %v, err %v", stored, err)
	}
	write(t, dir, "a", "existing a")
	refuse := func(_, _ string) (func(), error) { return nil, fs.ErrPermission }
	if restored, err := restoreWithLock(dir, "lock-failure", []string{"a"}, refuse); restored || err != nil {
		t.Fatalf("lock syscall failure should miss: restored %v, err %v", restored, err)
	}
	if read(t, dir, "a") != "existing a" {
		t.Fatal("unclassified error bypassed the ordinary lock")
	}
}
