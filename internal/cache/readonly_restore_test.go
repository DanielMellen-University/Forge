package cache

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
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
	// A captured manifest must not bless a later copy of changed bytes.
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

func TestReadOnlyRestoreReportsOutputWriteFailure(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "bin/output", "cached")
	if stored, err := Store(dir, "blocked-output", "app", []string{"bin/output"}); !stored || err != nil {
		t.Fatalf("initial store: stored %v, err %v", stored, err)
	}
	if err := os.RemoveAll(filepath.Join(dir, "bin")); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "bin", "not an output directory")
	if restored, err := restoreWithLock(dir, "blocked-output", []string{"bin/output"}, injectReadOnlyLock); restored || err == nil {
		t.Fatalf("output write failure: restored %v, err %v", restored, err)
	}
	if read(t, dir, "bin") != "not an output directory" {
		t.Fatal("failed restore touched the destination")
	}
}

func TestReadOnlyRestoreDoesNotStageWithinCacheState(t *testing.T) {
	dir := t.TempDir()
	entry := entryDir(dir, "state-output")
	if err := os.MkdirAll(entry, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, entry, "0", "abc")
	write(t, entry, manifestName, `{"version":1,"task":"app","outputs":[{"path":".forge/out","hash":"ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad","mode":420}]}`)
	if restored, err := restoreWithLock(dir, "state-output", []string{".forge/out"}, injectReadOnlyLock); restored || err != nil {
		t.Fatalf("lock-free restore into state: restored %v, err %v", restored, err)
	}
	children, err := os.ReadDir(filepath.Join(dir, state.DirName))
	if err != nil || len(children) != 1 || children[0].Name() != DirName {
		t.Fatalf("lock-free restore touched cache state: %v, err %v", children, err)
	}
}

func TestRestoreRejectsUnsafeLockLocation(t *testing.T) {
	if !entryLocksSupported {
		t.Skip("cross-process cache locks unavailable")
	}
	dir := t.TempDir()
	entry := entryDir(dir, "unsafe-lock-storage")
	if err := os.MkdirAll(entry, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, entry, "0", "abc")
	write(t, entry, manifestName, `{"version":1,"task":"app","outputs":[{"path":"out","hash":"ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad","mode":420}]}`)
	write(t, filepath.Join(dir, state.DirName), lockDirName, "not a directory")
	if restored, err := Restore(dir, "unsafe-lock-storage", []string{"out"}); restored || err != nil {
		t.Fatalf("unsafe lock storage should remain a miss: restored %v, err %v", restored, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "out")); !os.IsNotExist(err) {
		t.Fatalf("unsafe lock storage published an output: %v", err)
	}
}

func TestVerifiedStagingKeepsPermissiveOutputPrivate(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "blob", "abc")
	src, err := os.Open(filepath.Join(dir, "blob"))
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	out := storedOutput{Hash: "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad", Mode: 0o777}
	path, err := stageSnapshotOutput(dir, src, out)
	if err != nil || path == "" {
		t.Fatalf("stage: path %q, err %v", path, err)
	}
	t.Cleanup(func() { removeSnapshotOutput(path) })
	stageDir := filepath.Dir(path)
	if stageDir == dir || filepath.Dir(stageDir) != dir {
		t.Fatalf("verified copy should be in a private sibling directory: %s", path)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(stageDir)
		if err != nil || info.Mode().Perm()&0o077 != 0 {
			t.Fatalf("temporary directory is not private: %v, err %v", info, err)
		}
	}
	if read(t, stageDir, filepath.Base(path)) != "abc" {
		t.Fatal("wrong bytes staged")
	}
}
