package run

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
)

func cacheProject(t *testing.T) *project {
	t.Helper()
	src := "default app\n" +
		"task gen {\n  inputs = [\"v.txt\"]\n  outputs = [\"gen.txt\"]\n  command = [" + helper("copy", "v.txt", "gen.txt") + "]\n}\n" +
		"task app {\n  inputs = [\"gen.txt\"]\n  outputs = [\"bin/app\"]\n  command = [" + helper("copy", "gen.txt", "bin/app") + "]\n}\n"
	p := newProject(t, src)
	p.cache = true
	p.write("v.txt", "1")
	return p
}

func TestCacheRestoresDeletedOutputs(t *testing.T) {
	p := cacheProject(t)
	p.wantRan("app", "gen", "app")
	p.remove("bin/app")
	p.remove("gen.txt")
	ran, log := p.build("app")
	if len(ran) != 0 {
		t.Fatalf("ran %v, want restore only\n%s", ran, log)
	}
	if !strings.Contains(log, "forge: gen restored from cache") ||
		!strings.Contains(log, "forge: app restored from cache") {
		t.Fatalf("log %q", log)
	}
	if p.read("bin/app") != "1" {
		t.Fatal("restored output has wrong contents")
	}
	// And the next build is a plain skip again.
	ran, log = p.build("app")
	if len(ran) != 0 || !strings.Contains(log, "forge: app is up to date") {
		t.Fatalf("ran %v, log %q", ran, log)
	}
}

func TestCacheMissOnInputChange(t *testing.T) {
	p := cacheProject(t)
	p.wantRan("app", "gen", "app")
	p.write("v.txt", "2")
	p.remove("bin/app")
	ran, log := p.build("app")
	if strings.Join(ran, ",") != "gen,app" {
		t.Fatalf("ran %v\n%s", ran, log)
	}
	if p.read("bin/app") != "2" {
		t.Fatal("output not rebuilt from the new input")
	}
	// The new contents are cached too: deleting restores version 2.
	p.remove("bin/app")
	ran, _ = p.build("app")
	if len(ran) != 0 || p.read("bin/app") != "2" {
		t.Fatalf("ran %v, bin/app %q", ran, p.read("bin/app"))
	}
}

func TestCacheRestoresWithoutState(t *testing.T) {
	p := cacheProject(t)
	p.wantRan("app", "gen", "app")
	if err := os.Remove(filepath.Join(p.dir, ".forge", "state.json")); err != nil {
		t.Fatal(err)
	}
	p.remove("bin/app")
	ran, log := p.build("app")
	// gen restores from cache; app then restores too, nothing runs.
	if len(ran) != 0 {
		t.Fatalf("ran %v\n%s", ran, log)
	}
	if p.read("bin/app") != "1" {
		t.Fatal("wrong restored contents")
	}
}

func TestNoCacheReruns(t *testing.T) {
	p := cacheProject(t)
	p.wantRan("app", "gen", "app")
	p.remove("bin/app")
	// With the cache off the deleted output is rebuilt by running.
	f, err := buildfile.Read(filepath.Join(p.dir, "forge.build"))
	if err != nil {
		t.Fatal(err)
	}
	r := &Runner{Dir: p.dir, Stdout: &discardWriter{}, Stderr: &discardWriter{}, NoCache: true}
	ran, err := r.Build(f, "app")
	if err != nil || strings.Join(ran, ",") != "app" {
		t.Fatalf("ran %v, err %v", ran, err)
	}
}

type discardWriter struct{}

func (discardWriter) Write(p []byte) (int, error) { return len(p), nil }
