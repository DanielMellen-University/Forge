package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DanielMellen-University/Forge/internal/version"
)

func run(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)
	var out, errb bytes.Buffer
	code := Run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func writeBuild(t *testing.T, src string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "forge.build"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestVersion(t *testing.T) {
	for _, arg := range []string{"version", "--version"} {
		code, out, stderr := run(t, t.TempDir(), arg)
		if code != ExitOK || out != "forge "+version.Current+"\n" || stderr != "" {
			t.Fatalf("%s: code %d, out %q, stderr %q", arg, code, out, stderr)
		}
	}
}

func TestNoArgsIsUsageError(t *testing.T) {
	code, _, errb := run(t, t.TempDir())
	if code != ExitUsage || !strings.Contains(errb, "Usage:") {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
}

func TestUnknownCommand(t *testing.T) {
	code, _, errb := run(t, t.TempDir(), "biuld")
	if code != ExitUsage || !strings.Contains(errb, "unknown command \"biuld\"") {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
}

const listSample = "default app\n" +
	"\n" +
	"task gen {\n" +
	"    outputs = [\"gen/v.txt\"]\n" +
	"    command = [\"go\", \"run\", \"./gen\", \"a b\"]\n" +
	"}\n" +
	"\n" +
	"task app {\n" +
	"    deps = [gen]\n" +
	"    inputs = [\"main.go\"]\n" +
	"    outputs = [\"bin/app\"]\n" +
	"    command = [\"go\", \"build\", \"-o\", \"bin/app\", \".\"]\n" +
	"}\n"

func TestList(t *testing.T) {
	code, out, errb := run(t, writeBuild(t, listSample), "list")
	want := "gen\n" +
		"  outputs: gen/v.txt\n" +
		"  command: go run ./gen \"a b\"\n" +
		"app (default)\n" +
		"  deps: gen\n" +
		"  inputs: main.go\n" +
		"  outputs: bin/app\n" +
		"  command: go build -o bin/app .\n"
	if code != ExitOK || out != want {
		t.Fatalf("code %d, stderr %q\n got %q\nwant %q", code, errb, out, want)
	}
}

func TestListWithFileFlag(t *testing.T) {
	dir := writeBuild(t, listSample)
	if err := os.Rename(filepath.Join(dir, "forge.build"), filepath.Join(dir, "other.build")); err != nil {
		t.Fatal(err)
	}
	code, out, _ := run(t, dir, "list", "-f", "other.build")
	if code != ExitOK || !strings.Contains(out, "app (default)") {
		t.Fatalf("code %d, out %q", code, out)
	}
}

func TestListReportsBuildFileErrors(t *testing.T) {
	code, out, errb := run(t, writeBuild(t, "task app {\n  comand = [\"x\"]\n}\n"), "list")
	if code != ExitError || out != "" {
		t.Fatalf("code %d, out %q", code, out)
	}
	if !strings.Contains(errb, "forge.build:2:3: unknown task key \"comand\"") {
		t.Fatalf("stderr %q", errb)
	}
}

func TestListMissingFile(t *testing.T) {
	code, _, errb := run(t, t.TempDir(), "list")
	if code != ExitError || !strings.Contains(errb, "cannot read build file") {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
}

func TestListUnexpectedArgument(t *testing.T) {
	code, _, errb := run(t, writeBuild(t, listSample), "list", "extra")
	if code != ExitUsage || !strings.Contains(errb, "unexpected argument \"extra\"") {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
}

func TestCheckValid(t *testing.T) {
	code, out, _ := run(t, writeBuild(t, listSample), "check")
	if code != ExitOK || out != "forge.build: ok, 2 tasks\n" {
		t.Fatalf("code %d, out %q", code, out)
	}
}

func TestCheckInvalid(t *testing.T) {
	code, out, errb := run(t, writeBuild(t, "task a {\n  deps = [b]\n  inputs = [\"/x\"]\n}\n"), "check")
	want := "forge.build:2:11: task \"a\" depends on unknown task \"b\"\n" +
		"forge.build:3:13: inputs of task \"a\": path is absolute, use a path relative to the build file: \"/x\"\n"
	if code != ExitError || out != "" || errb != want {
		t.Fatalf("code %d, out %q, stderr %q", code, out, errb)
	}
}
