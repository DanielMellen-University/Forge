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
	r := &Runner{Dir: p.dir, Stdout: &out, Stderr: &errb}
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
