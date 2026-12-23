package releaseprep

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func copyPipeline(t *testing.T, root string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join(root, "examples", "pipeline"))); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestBundledPipelineProfilesPatternsAndCache(t *testing.T) {
	root := filepath.Join("..", "..")
	_, forge := buildNativeForge(t, root)
	example := copyPipeline(t, root)
	build := func(profile string) string {
		t.Helper()
		cmd := exec.Command(forge, "build", "--profile", profile, "-j", "2")
		cmd.Dir = example
		cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("pipeline %s: %v\n%s", profile, err, out)
		}
		return string(out)
	}
	read := func(profile, filename string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(example, "forge-out", profile, filename))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if output := build("debug"); !strings.Contains(output, "running red") || !strings.Contains(output, "running blue") {
		t.Fatalf("independent producers did not run: %s", output)
	}
	build("release")
	initialDebug := read("debug", "report.txt")
	initialRelease := read("release", "report.txt")
	if !strings.Contains(initialDebug, "Edition: debug") || !strings.Contains(initialDebug, "vermilion sample") ||
		!strings.Contains(initialRelease, "Edition: release") || strings.Contains(initialRelease, "Edition: debug") {
		t.Fatalf("bad scoped reports: debug=%q release=%q", initialDebug, initialRelease)
	}
	if out := build("debug"); !strings.Contains(out, "red is up to date") {
		t.Fatalf("unchanged input did not skip: %s", out)
	}
	if err := os.Remove(filepath.Join(example, "forge-out", "debug", "red.txt")); err != nil {
		t.Fatal(err)
	}
	if out := build("debug"); !strings.Contains(out, "red restored from cache") {
		t.Fatalf("expected cache restore: %s", out)
	}
	if err := os.WriteFile(filepath.Join(example, "data", "red", "nested", "new.txt"), []byte("new demo color\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := build("debug")
	if !strings.Contains(out, "running red") || !strings.Contains(out, "running report") ||
		!strings.Contains(out, "blue is up to date") || !strings.Contains(read("debug", "report.txt"), "new demo color") ||
		read("release", "report.txt") != initialRelease {
		t.Fatalf("recursive pattern/profile invalidation not isolated: %s", out)
	}
}
