package run

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
)

var helperExe string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "forge-helper")
	if err != nil {
		panic(err)
	}
	helperExe = filepath.Join(dir, "helper")
	if runtime.GOOS == "windows" {
		helperExe += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", helperExe, "./testdata/helper").CombinedOutput(); err != nil {
		panic(string(out))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func helper(args ...string) string {
	parts := []string{quote(helperExe)}
	for _, a := range args {
		parts = append(parts, quote(a))
	}
	return strings.Join(parts, ", ")
}

func quote(s string) string {
	return "\"" + strings.ReplaceAll(s, "\\", "\\\\") + "\""
}

func task(t *testing.T, body string) *buildfile.Task {
	t.Helper()
	f, err := buildfile.Parse("t.build", []byte("task t {\n"+body+"\n}\n"))
	if err != nil {
		t.Fatal(err)
	}
	return f.Tasks[0]
}

func TestTaskRunsCommandsInOrder(t *testing.T) {
	dir := t.TempDir()
	var out, errb bytes.Buffer
	r := &Runner{Dir: dir, Stdout: &out, Stderr: &errb}
	tk := task(t, "  command = ["+helper("append", "log.txt", "one")+"]\n  command = ["+helper("append", "log.txt", "two")+"]")
	if err := r.Task(tk); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "log.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "one\ntwo\n" {
		t.Fatalf("log: %q", data)
	}
}

func TestTaskRunsInDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "project")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	r := &Runner{Dir: dir, Stdout: &out, Stderr: &errb}
	if err := r.Task(task(t, "  command = ["+helper("pwd")+"]")); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != "project" {
		t.Fatalf("pwd: %q", out.String())
	}
}

func TestTaskFailure(t *testing.T) {
	var out, errb bytes.Buffer
	r := &Runner{Dir: t.TempDir(), Stdout: &out, Stderr: &errb}
	err := r.Task(task(t, "  command = ["+helper("fail")+"]\n  command = ["+helper("echo", "after")+"]"))
	if err == nil {
		t.Fatal("expected failure")
	}
	if !strings.Contains(err.Error(), "task \"t\" failed") || !strings.Contains(err.Error(), "exit status 3") {
		t.Fatalf("error: %v", err)
	}
	if strings.Contains(out.String(), "after") {
		t.Fatal("command after a failure should not run")
	}
	if !strings.Contains(errb.String(), "helper failed") {
		t.Fatalf("stderr: %q", errb.String())
	}
}

func TestTaskMissingProgram(t *testing.T) {
	r := &Runner{Dir: t.TempDir(), Stdout: os.Stdout, Stderr: os.Stderr}
	err := r.Task(task(t, "  command = [\"forge-no-such-program-xyz\"]"))
	if err == nil || !strings.Contains(err.Error(), "forge-no-such-program-xyz") {
		t.Fatalf("error: %v", err)
	}
}
