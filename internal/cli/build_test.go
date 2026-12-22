package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var helperExe string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "forge-cli-helper")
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

func readLog(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "log.txt"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestBuildRunsInDependencyOrder(t *testing.T) {
	src := "default app\n" +
		"task app {\n  deps = [compile]\n  command = [" + helper("append", "log.txt", "app") + "]\n}\n" +
		"task compile {\n  inputs = [\"gen.txt\"]\n  command = [" + helper("append", "log.txt", "compile") + "]\n}\n" +
		"task gen {\n  outputs = [\"gen.txt\"]\n  command = [" + helper("append", "log.txt", "gen") + "]\n}\n" +
		"task unrelated {\n  command = [" + helper("append", "log.txt", "unrelated") + "]\n}\n"
	dir := writeBuild(t, src)
	code, _, errb := run(t, dir, "build")
	if code != ExitOK {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
	if got := readLog(t, dir); got != "gen\ncompile\napp\n" {
		t.Fatalf("log %q", got)
	}
}

func TestBuildNamedTask(t *testing.T) {
	src := "default app\n" +
		"task app {\n  deps = [gen]\n  command = [" + helper("append", "log.txt", "app") + "]\n}\n" +
		"task gen {\n  command = [" + helper("append", "log.txt", "gen") + "]\n}\n"
	dir := writeBuild(t, src)
	code, _, errb := run(t, dir, "build", "gen")
	if code != ExitOK {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
	if got := readLog(t, dir); got != "gen\n" {
		t.Fatalf("log %q", got)
	}
}

func TestBuildReportsCycle(t *testing.T) {
	dir := writeBuild(t, "default a\ntask a { deps = [b] }\ntask b { deps = [c] }\ntask c { deps = [a] }\n")
	code, _, errb := run(t, dir, "build")
	if code != ExitError || !strings.Contains(errb, "forge.build: dependency cycle: a -> b -> c -> a") {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
}

func TestBuildStopsOnFailure(t *testing.T) {
	src := "default app\n" +
		"task app {\n  deps = [bad]\n  command = [" + helper("append", "log.txt", "app") + "]\n}\n" +
		"task bad {\n  command = [" + helper("fail") + "]\n}\n"
	dir := writeBuild(t, src)
	code, _, errb := run(t, dir, "build")
	if code != ExitError || !strings.Contains(errb, "task \"bad\" failed") || !strings.Contains(errb, "exit status 3") {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
	if _, err := os.Stat(filepath.Join(dir, "log.txt")); err == nil {
		t.Fatal("app ran after bad failed")
	}
}

func TestBuildNoDefault(t *testing.T) {
	code, _, errb := run(t, writeBuild(t, "task a {}\n"), "build")
	if code != ExitUsage || !strings.Contains(errb, "no default") {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
}

func TestBuildUnknownTask(t *testing.T) {
	code, _, errb := run(t, writeBuild(t, "task a {}\n"), "build", "b")
	if code != ExitUsage || !strings.Contains(errb, "unknown task \"b\"") {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
}

func TestBuildRunsRelativeToBuildFile(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	src := "task a {\n  command = [" + helper("append", "log.txt", "a") + "]\n}\n"
	if err := os.WriteFile(filepath.Join(sub, "forge.build"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errb := run(t, dir, "build", "-f", "sub/forge.build", "a")
	if code != ExitOK {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
	if got := readLog(t, sub); got != "a\n" {
		t.Fatalf("log %q", got)
	}
}

func TestOrderPrintsRunOrder(t *testing.T) {
	dir := writeBuild(t, "default app\ntask app { deps = [gen] }\ntask gen {}\ntask other {}\n")
	code, out, errb := run(t, dir, "order")
	if code != ExitOK || out != "gen\napp\n" {
		t.Fatalf("code %d, out %q, stderr %q", code, out, errb)
	}
}

func TestOrderAllTasksWithoutDefault(t *testing.T) {
	dir := writeBuild(t, "task b { deps = [a] }\ntask a {}\n")
	code, out, _ := run(t, dir, "order")
	if code != ExitOK || out != "a\nb\n" {
		t.Fatalf("code %d, out %q", code, out)
	}
}

func TestOrderReportsCycle(t *testing.T) {
	dir := writeBuild(t, "task x { deps = [y] }\ntask y { deps = [x] }\n")
	code, out, errb := run(t, dir, "order")
	if code != ExitError || out != "" || errb != "forge.build: dependency cycle: x -> y -> x\n" {
		t.Fatalf("code %d, out %q, stderr %q", code, out, errb)
	}
}

func TestOrderDoesNotRunCommands(t *testing.T) {
	dir := writeBuild(t, "default a\ntask a {\n  command = ["+helper("append", "log.txt", "a")+"]\n}\n")
	code, out, _ := run(t, dir, "order")
	if code != ExitOK || out != "a\n" {
		t.Fatalf("code %d, out %q", code, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "log.txt")); err == nil {
		t.Fatal("order ran a command")
	}
}

func TestFlagsAfterTaskName(t *testing.T) {
	dir := writeBuild(t, listSample)
	if err := os.Rename(filepath.Join(dir, "forge.build"), filepath.Join(dir, "other.build")); err != nil {
		t.Fatal(err)
	}
	code, out, errb := run(t, dir, "order", "app", "-f", "other.build")
	if code != ExitOK || out != "gen\napp\n" {
		t.Fatalf("order: code %d, out %q, stderr %q", code, out, errb)
	}
	// The gen command fails here, but a missing build file or usage
	// error would mean -f=other.build was not applied.
	code, _, errb = run(t, dir, "build", "gen", "-f=other.build")
	if code != ExitError || !strings.Contains(errb, "forge: running gen") {
		t.Fatalf("build: code %d, stderr %q", code, errb)
	}
	code, _, errb = run(t, dir, "build", "gen", "-x")
	if code != ExitUsage || !strings.Contains(errb, "-x") {
		t.Fatalf("unknown flag: code %d, stderr %q", code, errb)
	}
}
