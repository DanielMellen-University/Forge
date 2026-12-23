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

func TestGraphScopeAndUsageErrors(t *testing.T) {
	dir := writeBuild(t, drawingSample)
	code, out, errb := run(t, dir, "graph", "app", "-f", "forge.build")
	if code != ExitOK || errb != "" || !strings.Contains(out, "app (default, target)") ||
		strings.Contains(out, "independent") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, errb)
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"graph", "missing"}, "forge graph: unknown task"},
		{[]string{"graph", "app", "style"}, "expected at most one task"},
	} {
		code, out, errb = run(t, dir, tc.args...)
		if code != ExitUsage || out != "" || !strings.Contains(errb, tc.want) {
			t.Fatalf("args=%v code=%d stdout=%q stderr=%q", tc.args, code, out, errb)
		}
	}
}

func TestGraphDiagnosticsDoNotEchoInputTokens(t *testing.T) {
	const secret = "synthetic-secret-token"
	for _, input := range []string{
		"\"" + secret + "\"\n",
		"task app { inputs = [\"../" + secret + "\"] }\n",
	} {
		code, out, errb := run(t, writeBuild(t, input), "graph")
		if code != ExitError || out != "" || strings.Contains(errb, secret) ||
			!strings.Contains(errb, "forge.build:1:") || !strings.Contains(errb, "forge check") {
			t.Fatalf("code=%d stdout=%q stderr=%q", code, out, errb)
		}
	}
}
