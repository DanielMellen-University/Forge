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

func TestStatsAndClear(t *testing.T) {
	dir := t.TempDir()
	entries, bytes, err := Stats(dir)
	if err != nil || entries != 0 || bytes != 0 {
		t.Fatalf("empty: %d entries, %d bytes, err %v", entries, bytes, err)
	}
	write(t, dir, "a.txt", "a")
	write(t, dir, "b.txt", "bb")
	Store(dir, "k1", "a", []string{"a.txt"})
	Store(dir, "k2", "b", []string{"b.txt"})
	entries, bytes, err = Stats(dir)
	if err != nil || entries != 2 || bytes == 0 {
		t.Fatalf("stats: %d entries, %d bytes, err %v", entries, bytes, err)
	}
	if err := Clear(dir); err != nil {
		t.Fatal(err)
	}
	if Has(dir, "k1") || Has(dir, "k2") {
		t.Fatal("entries remain after clear")
	}
	if err := Clear(dir); err != nil {
		t.Fatalf("second clear: %v", err)
	}
}

func TestRestoreRejectsMissingBlobWithMissingHash(t *testing.T) {
	dir := t.TempDir()
	entry := entryDir(dir, "missing-blob")
	if err := os.MkdirAll(entry, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, entry, manifestName, `{"version":1,"outputs":[{"path":"out","hash":"missing","mode":420}]}`)
	if restored, err := Restore(dir, "missing-blob", []string{"out"}); restored || err != nil {
		t.Fatalf("missing blob should be a clean miss: restored %v, err %v", restored, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "out")); !os.IsNotExist(err) {
		t.Fatalf("restore touched the output: %v", err)
	}
}

func TestRestoreRejectsNonRegularManifest(t *testing.T) {
	dir := t.TempDir()
	entry := entryDir(dir, "manifest-directory")
	if err := os.MkdirAll(filepath.Join(entry, manifestName), 0o755); err != nil {
		t.Fatal(err)
	}
	if restored, err := Restore(dir, "manifest-directory", []string{"out"}); restored || err != nil {
		t.Fatalf("nonregular manifest: restored %v, err %v", restored, err)
	}
}

func TestStoreRejectsKeyOutsideCache(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "out", "contents")
	for _, key := range []string{"", ".", "..", "../escape", "inner/key", `inner\key`} {
		if stored, err := Store(dir, key, "app", []string{"out"}); stored || err == nil {
			t.Fatalf("key %q: stored %v, err %v", key, stored, err)
		}
	}
	if _, err := os.Stat(Dir(dir)); !os.IsNotExist(err) {
		t.Fatalf("invalid key touched the cache: %v", err)
	}
}

func TestStoreRepairsDamagedBlob(t *testing.T) {
	if !entryLocksSupported {
		t.Skip("cross-process repair lock unavailable")
	}
	dir := t.TempDir()
	const key = "damaged"
	paths := []string{"out"}
	write(t, dir, "out", "built first")
	if stored, err := Store(dir, key, "app", paths); !stored || err != nil {
		t.Fatalf("initial store: stored %v, err %v", stored, err)
	}
	write(t, entryDir(dir, key), "0", "damaged cached bytes")
	write(t, dir, "out", "rebuilt contents")
	if stored, err := Store(dir, key, "app", paths); !stored || err != nil {
		t.Fatalf("repair: stored %v, err %v", stored, err)
	}
	if err := os.Remove(filepath.Join(dir, "out")); err != nil {
		t.Fatal(err)
	}
	if restored, err := Restore(dir, key, paths); !restored || err != nil {
		t.Fatalf("restore after repair: restored %v, err %v", restored, err)
	}
	if got := read(t, dir, "out"); got != "rebuilt contents" {
		t.Fatalf("restored %q, want replacement", got)
	}
}

func TestStoreRetainsHealthyEntry(t *testing.T) {
	dir := t.TempDir()
	const key = "healthy"
	paths := []string{"out"}
	write(t, dir, "out", "first result")
	if err := os.Chmod(filepath.Join(dir, "out"), 0o755); err != nil {
		t.Fatal(err)
	}
	if stored, err := Store(dir, key, "app", paths); !stored || err != nil {
		t.Fatalf("initial store: stored %v, err %v", stored, err)
	}
	entry := entryDir(dir, key)
	metadata := read(t, entry, manifestName)
	info, err := os.Stat(entry)
	if err != nil {
		t.Fatal(err)
	}
	write(t, dir, "out", "different result")
	if err := os.Chmod(filepath.Join(dir, "out"), 0o644); err != nil {
		t.Fatal(err)
	}
	if stored, err := Store(dir, key, "app", paths); stored || err != nil {
		t.Fatalf("healthy entry should be kept: stored %v, err %v", stored, err)
	}
	still, err := os.Stat(entry)
	if err != nil || !os.SameFile(info, still) {
		t.Fatalf("healthy directory was replaced: %v", err)
	}
	if read(t, entry, manifestName) != metadata || read(t, entry, "0") != "first result" {
		t.Fatal("healthy manifest, mode or blob bytes changed")
	}
}

func TestRestoreChecksEveryBlobBeforeReplacingOutputs(t *testing.T) {
	dir := t.TempDir()
	const key = "two-outputs"
	paths := []string{"a", "b"}
	write(t, dir, "a", "cached a")
	write(t, dir, "b", "cached b")
	if stored, err := Store(dir, key, "app", paths); !stored || err != nil {
		t.Fatalf("initial store: stored %v, err %v", stored, err)
	}
	write(t, entryDir(dir, key), "1", "corrupt last blob")
	write(t, dir, "a", "existing a")
	if err := os.Remove(filepath.Join(dir, "b")); err != nil {
		t.Fatal(err)
	}
	if restored, err := Restore(dir, key, paths); restored || err != nil {
		t.Fatalf("expected miss: restored %v, err %v", restored, err)
	}
	if read(t, dir, "a") != "existing a" {
		t.Fatal("a cache miss overwrote the first output")
	}
	if _, err := os.Stat(filepath.Join(dir, "b")); !os.IsNotExist(err) {
		t.Fatalf("a cache miss touched the second output: %v", err)
	}
}

func TestStatsDoesNotCountActiveRepairWork(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "out", "output")
	if stored, err := Store(dir, "healthy", "app", []string{"out"}); !stored || err != nil {
		t.Fatalf("initial store: stored %v, err %v", stored, err)
	}
	count, bytes, err := Stats(dir)
	if err != nil || count != 1 || bytes == 0 {
		t.Fatalf("initial stats: %d entries, %d bytes, err %v", count, bytes, err)
	}
	for _, prefix := range []string{stagePrefix, repairPrefix} {
		work, err := os.MkdirTemp(Dir(dir), prefix)
		if err != nil {
			t.Fatal(err)
		}
		write(t, work, "temporary", "transient bytes")
	}
	if got, size, err := Stats(dir); err != nil || got != count || size != bytes {
		t.Fatalf("repair work counted: %d entries, %d bytes, err %v", got, size, err)
	}
}

func TestStoreDoesNotFollowCacheRootLink(t *testing.T) {
	dir := t.TempDir()
	other := t.TempDir()
	write(t, dir, "out", "synthetic new output")
	if err := os.Mkdir(filepath.Dir(Dir(dir)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, Dir(dir)); err != nil {
		t.Skipf("cannot make a synthetic directory link: %v", err)
	}
	write(t, other, "marker", "unrelated synthetic contents")
	if stored, err := Store(dir, "app", "app", []string{"out"}); stored || err == nil {
		t.Fatalf("linked root: stored %v, err %v", stored, err)
	}
	entries, err := os.ReadDir(other)
	if err != nil || len(entries) != 1 || entries[0].Name() != "marker" {
		t.Fatalf("linked destination was changed: %v, err %v", entries, err)
	}
	if read(t, other, "marker") != "unrelated synthetic contents" {
		t.Fatal("linked destination marker was overwritten")
	}
}

func TestRestoreCompatibleVersionOneEntry(t *testing.T) {
	dir := t.TempDir()
	const key = "original-v1"
	entry := entryDir(dir, key)
	if err := os.MkdirAll(entry, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, entry, "0", "abc")
	// A pre-existing v1 entry, independent of the new writer.
	write(t, entry, manifestName, `{"version":1,"task":"app","outputs":[{"path":"out","hash":"ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad","mode":420}]}`)
	if restored, err := Restore(dir, key, []string{"out"}); !restored || err != nil {
		t.Fatalf("legacy restore: restored %v, err %v", restored, err)
	}
	if read(t, dir, "out") != "abc" {
		t.Fatal("version 1 contents were not restored")
	}
}
