package graph

import (
	"testing"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
)

func load(t *testing.T, src string) *buildfile.File {
	t.Helper()
	f, err := buildfile.Parse("t.build", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if errs := buildfile.Validate(f); len(errs) > 0 {
		t.Fatalf("invalid build file: %v", buildfile.Errors(errs))
	}
	return f
}

func TestBuildExplicitDeps(t *testing.T) {
	g := Build(load(t, "task gen {}\ntask app { deps = [gen] }\ntask test { deps = [app, gen] }\n"))
	if got := g.Tasks(); len(got) != 3 || got[0] != "gen" || got[2] != "test" {
		t.Fatalf("tasks: %v", got)
	}
	d := g.Deps("test")
	if len(d) != 2 || d[0].Dep != "app" || d[1].Dep != "gen" || d[0].Input != "" {
		t.Fatalf("deps of test: %+v", d)
	}
	if len(g.Deps("gen")) != 0 {
		t.Fatalf("gen should have no deps")
	}
}
