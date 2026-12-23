package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const drawingSample = `default app
task app {
    inputs = ["obj/result"]
    deps = [style]
}
task style {}
task gen { outputs = ["obj/result"] }
task independent {}
`

func TestGraphTextAndFile(t *testing.T) {
	dir := writeBuild(t, drawingSample)
	if err := os.Rename(filepath.Join(dir, "forge.build"), filepath.Join(dir, "another.build")); err != nil {
		t.Fatal(err)
	}
	code, out, errb := run(t, dir, "graph", "-f", "another.build")
	want := "app (default)\n  depends on gen (inferred)\n  depends on style\n" +
		"gen\n  (no prerequisites)\nindependent\n  (no prerequisites)\nstyle\n  (no prerequisites)\n"
	if code != ExitOK || errb != "" || out != want {
		t.Fatalf("code=%d stdout=%q stderr=%q, want stdout=%q", code, out, errb, want)
	}
}

func TestGraphHelpDoesNotReadBuildFile(t *testing.T) {
	code, out, errb := run(t, t.TempDir(), "graph", "-h")
	if code != ExitOK || out != "" || !strings.Contains(errb, "Usage: forge graph") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, errb)
	}
}
