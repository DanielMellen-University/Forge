package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildUnknownProfileDoesNotRunOrCreateState(t *testing.T) {
	dir := writeBuild(t, `default app
profile debug {}
task app { command = ["never-start-this-placeholder"] }
`)
	for _, args := range [][]string{
		{"build", "--profile", "missing"},
		{"build", "--profile="},
	} {
		code, out, stderr := run(t, dir, args...)
		if code != ExitUsage || out != "" ||
			!(strings.Contains(stderr, "unknown profile") || strings.Contains(stderr, "needs a declared profile")) {
			t.Fatalf("%v: code %d stdout %q stderr %q", args, code, out, stderr)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, ".forge")); !os.IsNotExist(err) {
		t.Fatalf("invalid selection created build state: %v", err)
	}
}

func TestOrderAndGraphInspectSelectedProfileWithoutStateMutation(t *testing.T) {
	dir := writeBuild(t, `default dev
profile release { default ship }
task gen { outputs = ["{{out}}/item.txt"] }
task dev { inputs = ["{{out}}/item.txt"] }
task ship { inputs = ["{{out}}/item.txt"] }
`)
	code, out, stderr := run(t, dir, "order", "--profile", "release")
	if code != ExitOK || out != "gen\nship\n" || stderr != "" {
		t.Fatalf("order: code %d stdout %q stderr %q", code, out, stderr)
	}
	code, out, stderr = run(t, dir, "graph", "--profile=release")
	if code != ExitOK || stderr != "" || !strings.Contains(out, "ship (default)") ||
		strings.Contains(out, "dev (default)") || !strings.Contains(out, "depends on gen (inferred)") {
		t.Fatalf("graph: code %d stdout %q stderr %q", code, out, stderr)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 || files[0].Name() != "forge.build" {
		t.Fatalf("inspection modified project: %v, %v", files, err)
	}
}

func TestWatchRejectsUnknownProfileBeforeWatching(t *testing.T) {
	dir := writeBuild(t, "profile debug {}\ntask app {}\n")
	code, out, stderr := run(t, dir, "watch", "app", "--profile=missing")
	if code != ExitUsage || out != "" || !strings.Contains(stderr, "unknown profile") ||
		strings.Contains(stderr, "watching") {
		t.Fatalf("watch: code %d stdout %q stderr %q", code, out, stderr)
	}
}
