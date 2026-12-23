package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func incrementalProject(t *testing.T) string {
	src := "default app\n" +
		"task gen {\n  inputs = [\"v.txt\"]\n  outputs = [\"gen/v.txt\"]\n  command = [" + helper("copy", "v.txt", "gen/v.txt") + "]\n}\n" +
		"task app {\n  inputs = [\"gen/v.txt\"]\n  outputs = [\"bin/app\"]\n  command = [" + helper("copy", "gen/v.txt", "bin/app") + "]\n}\n"
	dir := writeBuild(t, src)
	writeFile(t, dir, "v.txt", "1")
	return dir
}

func TestBuildSkipsUpToDateTasks(t *testing.T) {
	dir := incrementalProject(t)
	code, _, errb := run(t, dir, "build")
	if code != ExitOK || !strings.Contains(errb, "forge: running gen") || !strings.Contains(errb, "forge: running app") {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
	code, _, errb = run(t, dir, "build")
	want := "forge: gen is up to date\nforge: app is up to date\n" +
		"build report for app:\n" +
		"  gen: skipped (up to date)\n" +
		"  app: skipped (up to date)\n" +
		"summary: 0 ran, 0 restored, 2 skipped, 0 failed, 0 not-run\n" +
		"forge: app done\n"
	if code != ExitOK || errb != want {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
}

func TestBuildRebuildsAfterInputChange(t *testing.T) {
	dir := incrementalProject(t)
	run(t, dir, "build")
	writeFile(t, dir, "v.txt", "2")
	code, _, errb := run(t, dir, "build")
	if code != ExitOK || !strings.Contains(errb, "forge: running gen") || !strings.Contains(errb, "forge: running app") {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
	data, err := os.ReadFile(filepath.Join(dir, "bin", "app"))
	if err != nil || string(data) != "2" {
		t.Fatalf("bin/app %q, err %v", data, err)
	}
}

func TestBuildStateNextToBuildFile(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	src := "task a {\n  outputs = [\"a.txt\"]\n  command = [" + helper("append", "a.txt", "a") + "]\n}\n"
	writeFile(t, sub, "forge.build", src)
	if code, _, errb := run(t, dir, "build", "-f", "sub/forge.build", "a"); code != ExitOK {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
	if _, err := os.Stat(filepath.Join(sub, ".forge", "state.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".forge")); err == nil {
		t.Fatal("state written in the current folder instead of the build file folder")
	}
	code, _, errb := run(t, dir, "build", "a", "-f", "sub/forge.build")
	if code != ExitOK || !strings.Contains(errb, "forge: a is up to date") {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
}

func TestBuildWarnsOnCorruptState(t *testing.T) {
	dir := incrementalProject(t)
	// --no-cache: with the output cache on, corrupt state still
	// restores outputs from cache instead of rerunning tasks.
	run(t, dir, "build", "--no-cache")
	writeFile(t, dir, ".forge/state.json", "not json")
	code, _, errb := run(t, dir, "build", "--no-cache")
	if code != ExitOK || !strings.Contains(errb, "forge: ignoring corrupt build state .forge/state.json") || !strings.Contains(errb, "forge: running app") {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
}
