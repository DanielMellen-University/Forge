package run

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
)

type project struct {
	t   *testing.T
	dir string
	src string
	// cache enables the output cache; off by default so incremental
	// tests see rebuilds instead of cache restores.
	cache bool
}

func newProject(t *testing.T, src string) *project {
	t.Helper()
	p := &project{t: t, dir: t.TempDir(), src: src}
	p.writeBuild(src)
	return p
}

func (p *project) writeBuild(src string) {
	p.t.Helper()
	p.src = src
	if err := os.WriteFile(filepath.Join(p.dir, "forge.build"), []byte(src), 0o644); err != nil {
		p.t.Fatal(err)
	}
}

func (p *project) write(name, content string) {
	p.t.Helper()
	full := filepath.Join(p.dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		p.t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		p.t.Fatal(err)
	}
}

func (p *project) remove(name string) {
	p.t.Helper()
	if err := os.Remove(filepath.Join(p.dir, filepath.FromSlash(name))); err != nil {
		p.t.Fatal(err)
	}
}

func (p *project) read(name string) string {
	p.t.Helper()
	data, err := os.ReadFile(filepath.Join(p.dir, filepath.FromSlash(name)))
	if err != nil {
		p.t.Fatal(err)
	}
	return string(data)
}

// build runs target and returns the tasks that ran.
func (p *project) build(target string) ([]string, string) {
	p.t.Helper()
	f, err := buildfile.Read(filepath.Join(p.dir, "forge.build"))
	if err != nil {
		p.t.Fatal(err)
	}
	var out, errb bytes.Buffer
	r := &Runner{Dir: p.dir, Stdout: &out, Stderr: &errb, NoCache: !p.cache}
	ran, err := r.Build(f, target)
	if err != nil {
		p.t.Fatalf("build: %v\n%s", err, errb.String())
	}
	return ran, errb.String()
}

func (p *project) wantRan(target string, want ...string) {
	p.t.Helper()
	ran, log := p.build(target)
	if strings.Join(ran, ",") != strings.Join(want, ",") {
		p.t.Fatalf("ran %v, want %v\n%s", ran, want, log)
	}
}

const chain = "default app\n" +
	"task gen {\n" +
	"  inputs = [\"version.txt\"]\n" +
	"  outputs = [\"gen/v.txt\"]\n" +
	"  command = [" + "%s" + "]\n" +
	"}\n" +
	"task app {\n" +
	"  inputs = [\"gen/v.txt\", \"main.txt\"]\n" +
	"  outputs = [\"bin/app\"]\n" +
	"  command = [" + "%s" + "]\n" +
	"}\n"

func chainProject(t *testing.T) *project {
	src := strings.Replace(chain, "%s", helper("copy", "version.txt", "gen/v.txt"), 1)
	src = strings.Replace(src, "%s", helper("copy", "gen/v.txt", "bin/app"), 1)
	p := newProject(t, src)
	p.write("version.txt", "1")
	p.write("main.txt", "main")
	return p
}

func TestFirstBuildRunsEverything(t *testing.T) {
	p := chainProject(t)
	p.wantRan("app", "gen", "app")
	if _, err := os.Stat(filepath.Join(p.dir, ".forge", "state.json")); err != nil {
		t.Fatal(err)
	}
}

func TestSecondBuildSkipsUpToDateTasks(t *testing.T) {
	p := chainProject(t)
	p.wantRan("app", "gen", "app")
	ran, log := p.build("app")
	if len(ran) != 0 {
		t.Fatalf("ran %v", ran)
	}
	if !strings.Contains(log, "forge: gen is up to date") || !strings.Contains(log, "forge: app is up to date") {
		t.Fatalf("log %q", log)
	}
}
func TestInputEditRebuildsTaskAndDownstream(t *testing.T) {
	p := chainProject(t)
	p.wantRan("app", "gen", "app")
	p.write("version.txt", "2")
	p.wantRan("app", "gen", "app")
	if got := p.read("bin/app"); got != "2" {
		t.Fatalf("bin/app %q", got)
	}
	p.wantRan("app")
}

func TestDownstreamInputEditRebuildsOnlyDownstream(t *testing.T) {
	p := chainProject(t)
	p.wantRan("app", "gen", "app")
	p.write("main.txt", "changed")
	p.wantRan("app", "app")
}

func TestSameSecondEditRebuilds(t *testing.T) {
	p := chainProject(t)
	p.wantRan("app", "gen", "app")
	full := filepath.Join(p.dir, "main.txt")
	info, err := os.Stat(full)
	if err != nil {
		t.Fatal(err)
	}
	// Same length and same modification time, different content.
	p.write("main.txt", "MAIN")
	if err := os.Chtimes(full, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	p.wantRan("app", "app")
}

func TestMissingOutputRebuilds(t *testing.T) {
	p := chainProject(t)
	p.wantRan("app", "gen", "app")
	p.remove("gen/v.txt")
	// gen rebuilds its missing output, so app rebuilds after it.
	p.wantRan("app", "gen", "app")
	if got := p.read("gen/v.txt"); got != "1" {
		t.Fatalf("gen/v.txt %q", got)
	}
}

func TestMissingLeafOutputRebuilds(t *testing.T) {
	p := chainProject(t)
	p.wantRan("app", "gen", "app")
	p.remove("bin/app")
	p.wantRan("app", "app")
}

func TestModifiedOutputRebuilds(t *testing.T) {
	p := chainProject(t)
	p.wantRan("app", "gen", "app")
	p.write("bin/app", "edited by hand")
	p.wantRan("app", "app")
	if got := p.read("bin/app"); got != "1" {
		t.Fatalf("bin/app %q", got)
	}
}

func TestModifiedUpstreamOutputRebuildsDownstream(t *testing.T) {
	p := chainProject(t)
	p.wantRan("app", "gen", "app")
	p.write("gen/v.txt", "edited")
	p.wantRan("app", "gen", "app")
}
func TestCommandChangeRebuilds(t *testing.T) {
	p := chainProject(t)
	p.wantRan("app", "gen", "app")
	p.writeBuild(strings.Replace(p.src, helper("copy", "gen/v.txt", "bin/app"), helper("copy", "gen/v.txt", "bin/app")+", "+helper("echo", "extra"), 1))
	p.wantRan("app", "app")
	p.wantRan("app")
}

func TestCommandChangeUpstreamRebuildsDownstream(t *testing.T) {
	p := chainProject(t)
	p.wantRan("app", "gen", "app")
	// The extra command leaves gen/v.txt unchanged, but app still
	// rebuilds because gen ran.
	p.writeBuild(strings.Replace(p.src, helper("copy", "version.txt", "gen/v.txt"), helper("copy", "version.txt", "gen/v.txt")+", "+helper("echo", "extra"), 1))
	p.wantRan("app", "gen", "app")
}

func TestDepsOnlyChangeRebuildsDownstream(t *testing.T) {
	src := "default app\n" +
		"task side {\n  outputs = [\"side.txt\"]\n  command = [" + helper("append", "side.txt", "side") + "]\n}\n" +
		"task app {\n  outputs = [\"app.txt\"]\n  command = [" + helper("append", "app.txt", "app") + "]\n}\n"
	p := newProject(t, src)
	p.wantRan("app", "app")
	p.wantRan("side", "side")
	p.writeBuild(strings.Replace(src, "task app {", "task app {\n  deps = [side]", 1))
	// side is already up to date, so it is skipped and app is not
	// forced to rebuild by it.
	p.wantRan("app")
}

func TestInputListChangeRebuilds(t *testing.T) {
	p := chainProject(t)
	p.wantRan("app", "gen", "app")
	p.write("extra.txt", "x")
	p.writeBuild(strings.Replace(p.src, `inputs = ["gen/v.txt", "main.txt"]`, `inputs = ["gen/v.txt", "main.txt", "extra.txt"]`, 1))
	p.wantRan("app", "app")
}
func TestCorruptStateRebuildsAndRecovers(t *testing.T) {
	p := chainProject(t)
	p.wantRan("app", "gen", "app")
	p.write(".forge/state.json", "{\"version\": 1, \"tasks\": {")
	ran, log := p.build("app")
	if strings.Join(ran, ",") != "gen,app" {
		t.Fatalf("ran %v", ran)
	}
	if !strings.Contains(log, "ignoring corrupt build state .forge/state.json") {
		t.Fatalf("log %q", log)
	}
	// The rebuilt state is valid again.
	p.wantRan("app")
}

func TestMissingStateRebuilds(t *testing.T) {
	p := chainProject(t)
	p.wantRan("app", "gen", "app")
	p.remove(".forge/state.json")
	ran, log := p.build("app")
	if strings.Join(ran, ",") != "gen,app" || strings.Contains(log, "state") {
		t.Fatalf("ran %v, log %q", ran, log)
	}
	p.wantRan("app")
}

func TestOtherStateVersionRebuilds(t *testing.T) {
	p := chainProject(t)
	p.wantRan("app", "gen", "app")
	p.write(".forge/state.json", "{\"version\": 42, \"tasks\": {}}")
	ran, log := p.build("app")
	if strings.Join(ran, ",") != "gen,app" || !strings.Contains(log, "version 42") {
		t.Fatalf("ran %v, log %q", ran, log)
	}
}

func TestFailedTaskIsNotRecorded(t *testing.T) {
	src := "default a\n" +
		"task a {\n  inputs = [\"in.txt\"]\n  outputs = [\"out.txt\"]\n" +
		"  command = [" + helper("copy", "in.txt", "out.txt") + "]\n" +
		"  command = [" + helper("fail") + "]\n}\n"
	p := newProject(t, src)
	p.write("in.txt", "x")
	f, err := buildfile.Read(filepath.Join(p.dir, "forge.build"))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		var out, errb bytes.Buffer
		r := &Runner{Dir: p.dir, Stdout: &out, Stderr: &errb, NoCache: !p.cache}
		if _, err := r.Build(f, "a"); err == nil {
			t.Fatal("expected failure")
		}
		if !strings.Contains(errb.String(), "forge: running a") {
			t.Fatalf("failed task was skipped: %q", errb.String())
		}
	}
}

func TestStateSavedForTasksBeforeFailure(t *testing.T) {
	src := "default b\n" +
		"task a {\n  inputs = [\"in.txt\"]\n  outputs = [\"a.txt\"]\n  command = [" + helper("copy", "in.txt", "a.txt") + "]\n}\n" +
		"task b {\n  deps = [a]\n  command = [" + helper("fail") + "]\n}\n"
	p := newProject(t, src)
	p.write("in.txt", "x")
	f, err := buildfile.Read(filepath.Join(p.dir, "forge.build"))
	if err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	r := &Runner{Dir: p.dir, Stdout: &out, Stderr: &errb, NoCache: !p.cache}
	if _, err := r.Build(f, "b"); err == nil {
		t.Fatal("expected failure")
	}
	errb.Reset()
	ran, err := r.Build(f, "b")
	if err == nil {
		t.Fatal("expected failure")
	}
	if len(ran) != 0 || !strings.Contains(errb.String(), "forge: a is up to date") {
		t.Fatalf("ran %v, log %q", ran, errb.String())
	}
}
func TestTaskWithoutOutputsSkippedUntilInputChanges(t *testing.T) {
	src := "default test\n" +
		"task test {\n  inputs = [\"main.txt\"]\n  command = [" + helper("append", "log.txt", "test") + "]\n}\n"
	p := newProject(t, src)
	p.write("main.txt", "1")
	p.wantRan("test", "test")
	p.wantRan("test")
	p.write("main.txt", "2")
	p.wantRan("test", "test")
	if got := p.read("log.txt"); got != "test\ntest\n" {
		t.Fatalf("log %q", got)
	}
}

func TestTaskWithoutInputsSkippedUntilCommandChanges(t *testing.T) {
	src := "default stamp\n" +
		"task stamp {\n  outputs = [\"stamp.txt\"]\n  command = [" + helper("append", "stamp.txt", "x") + "]\n}\n"
	p := newProject(t, src)
	p.wantRan("stamp", "stamp")
	p.wantRan("stamp")
	p.writeBuild(strings.Replace(src, "\"x\"]", "\"y\"]", 1))
	p.wantRan("stamp", "stamp")
}

func TestTaskWithoutInputsOrOutputsRunsOnce(t *testing.T) {
	src := "default hello\n" +
		"task hello {\n  command = [" + helper("append", "log.txt", "hello") + "]\n}\n"
	p := newProject(t, src)
	p.wantRan("hello", "hello")
	p.wantRan("hello")
	p.wantRan("hello")
	if got := p.read("log.txt"); got != "hello\n" {
		t.Fatalf("log %q", got)
	}
}

func TestTaskWithoutCommands(t *testing.T) {
	src := "default all\n" +
		"task a {\n  inputs = [\"a.txt\"]\n  command = [" + helper("append", "log.txt", "a") + "]\n}\n" +
		"task all {\n  deps = [a]\n}\n"
	p := newProject(t, src)
	p.write("a.txt", "1")
	p.wantRan("all", "a", "all")
	p.wantRan("all")
	p.write("a.txt", "2")
	p.wantRan("all", "a", "all")
}

func TestMissingInputDoesNotForceRebuild(t *testing.T) {
	src := "default a\n" +
		"task a {\n  inputs = [\"optional.txt\"]\n  outputs = [\"out.txt\"]\n  command = [" + helper("append", "out.txt", "a") + "]\n}\n"
	p := newProject(t, src)
	p.wantRan("a", "a")
	p.wantRan("a")
	p.write("optional.txt", "now here")
	p.wantRan("a", "a")
	p.wantRan("a")
	p.remove("optional.txt")
	p.wantRan("a", "a")
}

func TestOutputNeverCreatedRunsEveryTime(t *testing.T) {
	src := "default a\n" +
		"task a {\n  outputs = [\"never.txt\"]\n  command = [" + helper("append", "log.txt", "a") + "]\n}\n"
	p := newProject(t, src)
	p.wantRan("a", "a")
	p.wantRan("a", "a")
}
func TestNestedPathsAndCleanedSpellings(t *testing.T) {
	src := "default a\n" +
		"task a {\n  inputs = [\"./src/deep/in.txt\"]\n  outputs = [\"out/deep/o.txt\"]\n  command = [" + helper("copy", "src/deep/in.txt", "out/deep/o.txt") + "]\n}\n"
	p := newProject(t, src)
	p.write("src/deep/in.txt", "1")
	p.wantRan("a", "a")
	p.wantRan("a")
	st := p.read(".forge/state.json")
	if !strings.Contains(st, `"src/deep/in.txt"`) || !strings.Contains(st, `"out/deep/o.txt"`) || strings.Contains(st, "\\\\") {
		t.Fatalf("state %s", st)
	}
	// The same files spelled differently are the same inputs.
	p.writeBuild(strings.Replace(src, "./src/deep/in.txt", "src//deep/in.txt", 1))
	p.wantRan("a")
	p.write("src/deep/in.txt", "2")
	p.wantRan("a", "a")
}

func TestStateFromOtherPlatformReadsTheSame(t *testing.T) {
	p := chainProject(t)
	p.wantRan("app", "gen", "app")
	st := p.read(".forge/state.json")
	// Rewrite the state with CRLF line endings, as a file copied from
	// a Windows checkout with different settings could have.
	p.write(".forge/state.json", strings.ReplaceAll(st, "\n", "\r\n"))
	p.wantRan("app")
}

func TestDirectoryInputIsAnError(t *testing.T) {
	src := "default a\n" +
		"task a {\n  inputs = [\"src\"]\n  command = [" + helper("echo", "a") + "]\n}\n"
	p := newProject(t, src)
	p.write("src/x.txt", "1")
	f, err := buildfile.Read(filepath.Join(p.dir, "forge.build"))
	if err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	r := &Runner{Dir: p.dir, Stdout: &out, Stderr: &errb, NoCache: !p.cache}
	_, err = r.Build(f, "a")
	if err == nil || !strings.Contains(err.Error(), `task "a": src: is a directory`) {
		t.Fatalf("err %v", err)
	}
}
