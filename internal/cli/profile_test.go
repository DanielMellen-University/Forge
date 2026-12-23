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
