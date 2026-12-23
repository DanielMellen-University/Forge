package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
