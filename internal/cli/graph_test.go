package cli

import (
	"bytes"
	"io"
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

func TestGraphOutputFormats(t *testing.T) {
	dir := writeBuild(t, drawingSample)
	code, out, errb := run(t, dir, "graph", "app", "--format", "dot")
	dot := "digraph forge {\n  rankdir=LR;\n  n0 [label=\"app (default, target)\"];\n" +
		"  n1 [label=\"gen\"];\n  n2 [label=\"style\"];\n" +
		"  n1 -> n0 [style=dashed, label=\"inferred\"];\n  n2 -> n0;\n}\n"
	if code != ExitOK || errb != "" || out != dot {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, errb)
	}
	code, out, errb = run(t, dir, "graph", "--format=mermaid", "app")
	mermaid := "flowchart LR\n  n0[\"app (default, target)\"]\n  n1[\"gen\"]\n  n2[\"style\"]\n" +
		"  n1 -. inferred .-> n0\n  n2 --> n0\n"
	if code != ExitOK || errb != "" || out != mermaid {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, errb)
	}
	code, out, errb = run(t, t.TempDir(), "graph", "--format=not-a-format")
	if code != ExitUsage || out != "" || !strings.Contains(errb, "--format must be text, dot, or mermaid") {
		t.Fatalf("invalid format = code %d stdout=%q stderr=%q", code, out, errb)
	}
}

type graphShortWriter struct{}

func (graphShortWriter) Write([]byte) (int, error) {
	return 0, nil
}

func TestGraphOutputWriteFailuresAreNotSuccess(t *testing.T) {
	path := filepath.Join(writeBuild(t, drawingSample), "forge.build")
	for _, out := range []io.Writer{graphShortWriter{}, failedGraphWriter{}} {
		var errb bytes.Buffer
		code := Run([]string{"graph", "-f", path}, out, &errb)
		if code != ExitError || !strings.Contains(errb.String(), "cannot write output") {
			t.Fatalf("code=%d stderr=%q", code, errb.String())
		}
	}
}

type failedGraphWriter struct{}

func (failedGraphWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func TestGraphCycleOutputMatchesOrderWithoutPartialDrawing(t *testing.T) {
	for _, src := range []string{
		"task zeta { deps = [alpha] }\ntask alpha { deps = [zeta] }\n",
		"task zeta { deps = [alpha] }\ntask alpha { inputs = [\"result.txt\"] }\n",
	} {
		// In the second file add the producing declaration inside zeta.
		if strings.Contains(src, "result.txt") {
			src = strings.Replace(src, "deps = [alpha] }", "deps = [alpha]\n outputs = [\"result.txt\"]\n}", 1)
		}
		dir := writeBuild(t, src)
		order, orderOut, orderErr := run(t, dir, "order")
		if order != ExitError || orderOut != "" || !strings.Contains(orderErr, "dependency cycle: zeta -> alpha -> zeta") {
			t.Fatalf("order code=%d stdout=%q stderr=%q", order, orderOut, orderErr)
		}
		for _, format := range []string{"text", "dot", "mermaid"} {
			code, out, errb := run(t, dir, "graph", "--format", format)
			if code != ExitError || out != "" || errb != orderErr {
				t.Fatalf("format=%s code=%d stdout=%q stderr=%q want stderr=%q", format, code, out, errb, orderErr)
			}
		}
	}
}

func TestGraphDoesNotExecuteTasksOrExposeInputsOrSettingValues(t *testing.T) {
	dir := writeBuild(t, `default build
setting KEY = "synthetic-setting-secret"
task build {
    inputs = ["generated/synthetic-path-secret"]
    env TOKEN = setting KEY
    env OTHER = "synthetic-env-secret"
    command = ["a-command-that-does-not-exist", "synthetic-command-secret"]
}
task gen {
    outputs = ["generated/synthetic-path-secret"]
    command = ["also-does-not-exist"]
}
`)
	for _, format := range []string{"text", "dot", "mermaid"} {
		code, out, errb := run(t, dir, "graph", "--format", format)
		if code != ExitOK || errb != "" || !strings.Contains(out, "build") ||
			!strings.Contains(out, "gen") || !strings.Contains(out, "inferred") {
			t.Fatalf("format=%s code=%d stdout=%q stderr=%q", format, code, out, errb)
		}
		for _, private := range []string{"synthetic-", "does-not-exist", "TOKEN", "OTHER", "KEY"} {
			if strings.Contains(out, private) {
				t.Fatalf("format %s exposed %q in %q", format, private, out)
			}
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "forge.build" {
		t.Fatalf("read-only graph changed the fixture: %v, %v", entries, err)
	}
}

func TestGraphFormatsAreIdenticalAcrossDeclarationOrderAndLineEndings(t *testing.T) {
	first := writeBuild(t, `default app
task app {
    deps = [style, gén]
    inputs = ["artifacts/**/*.log"]
}
task unused {}
task style {}
task gén {}
task asset { outputs = ["artifacts/deep/results.log"] }
`)
	second := writeBuild(t, strings.ReplaceAll(`task asset { outputs = ["artifacts/deep/results.log"] }
task gén {}
task style {}
task unused {}
task app {
    deps = [gén, style]
    inputs = ["artifacts/**/*.log"]
}
default app
`, "\n", "\r\n"))
	for _, format := range []string{"text", "dot", "mermaid"} {
		codeA, outA, errA := run(t, first, "graph", "--format", format)
		codeB, outB, errB := run(t, second, "graph", "--format", format)
		if codeA != ExitOK || codeB != ExitOK || errA != "" || errB != "" || outA != outB ||
			strings.ContainsRune(outA, '\r') || !strings.Contains(outA, "gén") {
			t.Fatalf("format=%s A=(%d,%q,%q), B=(%d,%q,%q)", format, codeA, outA, errA, codeB, outB, errB)
		}
	}
}

func TestGraphTargetCanBeDrawnDespiteUnrelatedCycle(t *testing.T) {
	dir := writeBuild(t, "default clean\ntask bad { deps = [bad] }\n"+
		"task clean { deps = [gen] }\ntask gen {}\n")
	for _, format := range []string{"text", "dot", "mermaid"} {
		code, out, errb := run(t, dir, "graph", "--format", format)
		if code != ExitError || out != "" || !strings.Contains(errb, "dependency cycle: bad -> bad") {
			t.Fatalf("full %s code=%d stdout=%q stderr=%q", format, code, out, errb)
		}
		code, out, errb = run(t, dir, "graph", "clean", "--format", format)
		if code != ExitOK || errb != "" || strings.Contains(out, "bad") ||
			!strings.Contains(out, "clean (default, target)") || !strings.Contains(out, "gen") {
			t.Fatalf("scoped %s code=%d stdout=%q stderr=%q", format, code, out, errb)
		}
	}
}

func TestGraphUsesDeclaredOutputsForGlobsAndDoesNotDuplicateEdges(t *testing.T) {
	dir := writeBuild(t, `task producer {
    outputs = ["out/root.txt", "out/nested/leaf.txt"]
}
task explicit {
    deps = [producer]
    inputs = ["out/**/*.txt"]
}
task inferred {
    inputs = ["out/**/*.txt", "out/nested/leaf.txt"]
}
`)
	code, out, errb := run(t, dir, "graph")
	if code != ExitOK || errb != "" || out !=
		"explicit\n  depends on producer\ninferred\n  depends on producer (inferred)\nproducer\n  (no prerequisites)\n" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, errb)
	}
	if _, err := os.Stat(filepath.Join(dir, "out")); !os.IsNotExist(err) {
		t.Fatalf("graph read required generated outputs: %v", err)
	}
}

func TestGraphFormatsHandleAnEmptyBuildWithoutPhantomNodes(t *testing.T) {
	dir := writeBuild(t, "# no tasks\n")
	for format, want := range map[string]string{
		"text":    "No tasks.\n",
		"dot":     "digraph forge {\n  rankdir=LR;\n}\n",
		"mermaid": "flowchart LR\n",
	} {
		code, out, errb := run(t, dir, "graph", "--format", format)
		if code != ExitOK || errb != "" || out != want {
			t.Fatalf("format=%s code=%d stdout=%q stderr=%q, want %q", format, code, out, errb, want)
		}
	}
}
