package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DanielMellen-University/Forge/internal/cache"
)

func cacheSample(t *testing.T) string {
	t.Helper()
	src := "default app\n" +
		"task app {\n  inputs = [\"v.txt\"]\n  outputs = [\"bin/app\"]\n  command = [" + helper("copy", "v.txt", "bin/app") + "]\n}\n"
	dir := writeBuild(t, src)
	writeFile(t, dir, "v.txt", "1")
	return dir
}

func TestCacheCommand(t *testing.T) {
	dir := cacheSample(t)
	code, out, _ := run(t, dir, "cache")
	if code != ExitOK || !strings.Contains(out, "0 cache entries") {
		t.Fatalf("code %d, out %q", code, out)
	}
	if code, _, errb := run(t, dir, "build"); code != ExitOK {
		t.Fatalf("build code %d, stderr %q", code, errb)
	}
	code, out, _ = run(t, dir, "cache")
	if code != ExitOK || !strings.Contains(out, "1 cache entry") {
		t.Fatalf("code %d, out %q", code, out)
	}
	code, out, _ = run(t, dir, "cache", "clear")
	if code != ExitOK || !strings.Contains(out, "cleared 1 cache entry") {
		t.Fatalf("code %d, out %q", code, out)
	}
	code, out, _ = run(t, dir, "cache")
	if code != ExitOK || !strings.Contains(out, "0 cache entries") {
		t.Fatalf("code %d, out %q", code, out)
	}
}

func TestBuildRestoresFromCache(t *testing.T) {
	dir := cacheSample(t)
	run(t, dir, "build")
	if err := os.Remove(filepath.Join(dir, "bin", "app")); err != nil {
		t.Fatal(err)
	}
	code, _, errb := run(t, dir, "build")
	if code != ExitOK || !strings.Contains(errb, "forge: app restored from cache") {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
	data, err := os.ReadFile(filepath.Join(dir, "bin", "app"))
	if err != nil || string(data) != "1" {
		t.Fatalf("bin/app %q, err %v", data, err)
	}
}

func TestBuildNoCacheFlag(t *testing.T) {
	dir := cacheSample(t)
	run(t, dir, "build")
	os.Remove(filepath.Join(dir, "bin", "app"))
	code, _, errb := run(t, dir, "build", "--no-cache")
	if code != ExitOK || !strings.Contains(errb, "forge: running app") {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
}

func singleCacheEntry(t *testing.T, dir string) string {
	t.Helper()
	entries, err := os.ReadDir(cache.Dir(dir))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || !entries[0].IsDir() {
		t.Fatalf("expected one complete entry, got %v", entries)
	}
	return filepath.Join(cache.Dir(dir), entries[0].Name())
}

func checkCLIRepair(t *testing.T, dir string, damage func(string)) {
	t.Helper()
	if code, _, log := run(t, dir, "build"); code != ExitOK || !strings.Contains(log, "forge: running app") {
		t.Fatalf("initial build: code %d, log %q", code, log)
	}
	entry := singleCacheEntry(t, dir)
	damage(entry)
	out := filepath.Join(dir, "bin", "app")
	if err := os.Remove(out); err != nil {
		t.Fatal(err)
	}
	if code, _, log := run(t, dir, "build"); code != ExitOK ||
		!strings.Contains(log, "forge: running app") || strings.Contains(log, "cannot store") {
		t.Fatalf("rebuild: code %d, log %q", code, log)
	}
	if data, err := os.ReadFile(out); err != nil || string(data) != "1" {
		t.Fatalf("rebuilt output %q, err %v", data, err)
	}
	if singleCacheEntry(t, dir) != entry {
		t.Fatal("repair changed the key")
	}
	if err := os.Remove(out); err != nil {
		t.Fatal(err)
	}
	if code, _, log := run(t, dir, "build"); code != ExitOK ||
		!strings.Contains(log, "forge: app restored from cache") || strings.Contains(log, "forge: running app") {
		t.Fatalf("post-repair build: code %d, log %q", code, log)
	}
	if data, err := os.ReadFile(out); err != nil || string(data) != "1" {
		t.Fatalf("restored output %q, err %v", data, err)
	}
}

func TestBuildRepairsDamagedCachedOutput(t *testing.T) {
	dir := cacheSample(t)
	checkCLIRepair(t, dir, func(entry string) {
		writeFile(t, entry, "0", "different cached bytes")
	})
}

func TestBuildRepairsInvalidCacheJSON(t *testing.T) {
	dir := cacheSample(t)
	checkCLIRepair(t, dir, func(entry string) {
		writeFile(t, entry, "manifest.json", "{bad json")
	})
}

func TestBuildRepairsUnsupportedCacheVersion(t *testing.T) {
	dir := cacheSample(t)
	checkCLIRepair(t, dir, func(entry string) {
		data, err := os.ReadFile(filepath.Join(entry, "manifest.json"))
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data, &fields); err != nil {
			t.Fatal(err)
		}
		fields["version"] = json.RawMessage("99")
		data, err = json.Marshal(fields)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, entry, "manifest.json", string(data))
	})
}

func TestBuildReportsCacheSaveFailureWithoutAHit(t *testing.T) {
	dir := cacheSample(t)
	if code, _, log := run(t, dir, "build"); code != ExitOK {
		t.Fatalf("initial build: code %d, log %q", code, log)
	}
	entry := singleCacheEntry(t, dir)
	// Replace the directory with a regular file inside this isolated
	// project. Forge cannot safely treat it as a damaged directory.
	if err := os.RemoveAll(entry); err != nil {
		t.Fatal(err)
	}
	const obstruction = "not a cache directory"
	if err := os.WriteFile(entry, []byte(obstruction), 0o644); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := os.Remove(filepath.Join(dir, "bin", "app")); err != nil {
			t.Fatal(err)
		}
		code, _, log := run(t, dir, "build")
		if code != ExitOK || !strings.Contains(log, "forge: running app") ||
			!strings.Contains(log, "forge: cannot store app in cache:") ||
			strings.Contains(log, "restored from cache") {
			t.Fatalf("failed save: code %d, log %q", code, log)
		}
	}
	if data, err := os.ReadFile(entry); err != nil || string(data) != obstruction {
		t.Fatalf("cache path obstruction was changed: %q, err %v", data, err)
	}
}
