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
