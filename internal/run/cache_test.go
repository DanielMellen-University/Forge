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
