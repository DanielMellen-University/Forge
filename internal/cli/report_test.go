package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildPrintsTextReport(t *testing.T) {
	dir := incrementalProject(t)
	code, out, errb := run(t, dir, "build")
	if code != ExitOK {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
	for _, want := range []string{
		"build report for app:\n",
		"  gen: ran (no previous build recorded)\n",
		"  app: ran (no previous build recorded)\n",
		"summary: 2 ran, 0 restored, 0 skipped, 0 failed, 0 not-run\n",
		"forge: app done\n",
	} {
		if !strings.Contains(errb, want) {
			t.Fatalf("stderr missing %q:\n%s", want, errb)
		}
	}
	if out != "" {
		t.Fatalf("text report leaked to stdout: %q", out)
	}
	// The second build reports both tasks skipped, with the reason.
	code, _, errb = run(t, dir, "build", "--report=text")
	if code != ExitOK || !strings.Contains(errb, "  gen: skipped (up to date)\n") ||
		!strings.Contains(errb, "summary: 0 ran, 0 restored, 2 skipped, 0 failed, 0 not-run\n") {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
}

func TestBuildReportNone(t *testing.T) {
	dir := incrementalProject(t)
	code, out, errb := run(t, dir, "build", "--report=none")
	if code != ExitOK || strings.Contains(errb, "build report") || out != "" {
		t.Fatalf("code %d, out %q, stderr %q", code, out, errb)
	}
	if !strings.Contains(errb, "forge: app done\n") {
		t.Fatalf("stderr %q", errb)
	}
}

func TestBuildReportRejectsBadFormat(t *testing.T) {
	dir := incrementalProject(t)
	code, _, errb := run(t, dir, "build", "--report", "yaml")
	if code != ExitUsage || !strings.Contains(errb, "--report must be text, json, or none") {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
	if _, err := os.Stat(filepath.Join(dir, "bin", "app")); err == nil {
		t.Fatal("build ran despite the bad --report value")
	}
}

func TestBuildPrintsReportOnFailure(t *testing.T) {
	src := "default app\n" +
		"task app {\n  deps = [bad]\n  command = [" + helper("append", "log.txt", "app") + "]\n}\n" +
		"task bad {\n  command = [" + helper("fail") + "]\n}\n"
	dir := writeBuild(t, src)
	code, _, errb := run(t, dir, "build")
	if code != ExitError {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
	for _, want := range []string{
		"build report for app:\n",
		"  bad: failed (exit status 3): ",
		"fail\n",
		"  app: not-run (dependency failed: bad)\n",
		"summary: 0 ran, 0 restored, 0 skipped, 1 failed, 1 not-run\n",
		"task \"bad\" failed",
	} {
		if !strings.Contains(errb, want) {
			t.Fatalf("stderr missing %q:\n%s", want, errb)
		}
	}
}
