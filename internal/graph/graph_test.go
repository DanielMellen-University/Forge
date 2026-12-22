package graph

import (
	"strings"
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

func TestBuildImplicitDeps(t *testing.T) {
	g := Build(load(t, "task gen { outputs = [\"gen/v.txt\"] }\n"+
		"task app { inputs = [\"./gen//v.txt\", \"main.go\"] }\n"+
		"task pack {\n inputs = [\"gen/v.txt\"]\n deps = [gen]\n}\n"))
	d := g.Deps("app")
	if len(d) != 1 || d[0].Dep != "gen" || d[0].Input != "gen/v.txt" {
		t.Fatalf("deps of app: %+v", d)
	}
	if d := g.Deps("pack"); len(d) != 1 || d[0].Dep != "gen" || d[0].Input != "" {
		t.Fatalf("explicit dep should not be duplicated: %+v", d)
	}
}

func TestBuildNoSelfEdgeFromOwnOutput(t *testing.T) {
	g := Build(load(t, "task a {\n inputs = [\"log.txt\"]\n outputs = [\"log.txt\"]\n}\n"))
	if d := g.Deps("a"); len(d) != 0 {
		t.Fatalf("task should not depend on itself through its own output: %+v", d)
	}
}

func order(t *testing.T, src string) string {
	t.Helper()
	o, err := Build(load(t, src)).Order()
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(o, " ")
}

func TestOrderRespectsDeps(t *testing.T) {
	got := order(t, "task app { deps = [gen] }\ntask gen {}\ntask test { deps = [app] }\n")
	if got != "gen app test" {
		t.Fatalf("got %q", got)
	}
}

func TestOrderKeepsFileOrderWhenIndependent(t *testing.T) {
	got := order(t, "task c {}\ntask a {}\ntask b {}\n")
	if got != "c a b" {
		t.Fatalf("got %q", got)
	}
}

func TestOrderImplicitDeps(t *testing.T) {
	got := order(t, "task app { inputs = [\"gen/v.txt\"] }\ntask gen { outputs = [\"gen/v.txt\"] }\n")
	if got != "gen app" {
		t.Fatalf("got %q", got)
	}
}
