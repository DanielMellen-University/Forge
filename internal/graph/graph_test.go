package graph

import (
	"errors"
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

func cycle(t *testing.T, src string) string {
	t.Helper()
	_, err := Build(load(t, src)).Order()
	if err == nil {
		t.Fatal("expected a cycle error")
	}
	var c *CycleError
	if !errors.As(err, &c) {
		t.Fatalf("got %T: %v", err, err)
	}
	return err.Error()
}

func TestCycleTwoTasks(t *testing.T) {
	got := cycle(t, "task a { deps = [b] }\ntask b { deps = [a] }\n")
	if got != "dependency cycle: a -> b -> a" {
		t.Fatalf("got %q", got)
	}
}

func TestCycleSelf(t *testing.T) {
	got := cycle(t, "task a { deps = [a] }\n")
	if got != "dependency cycle: a -> a" {
		t.Fatalf("got %q", got)
	}
}

func TestCycleThroughImplicitDep(t *testing.T) {
	got := cycle(t, "task a {\n deps = [b]\n outputs = [\"a.txt\"]\n}\n"+
		"task b { inputs = [\"a.txt\"] }\n"+
		"task free {}\n")
	if got != "dependency cycle: a -> b -> a" {
		t.Fatalf("got %q", got)
	}
}

func TestCycleLonger(t *testing.T) {
	got := cycle(t, "task ok {}\ntask a { deps = [b] }\ntask b { deps = [c] }\ntask c { deps = [a] }\n")
	if got != "dependency cycle: a -> b -> c -> a" {
		t.Fatalf("got %q", got)
	}
}

func TestNeededOnlyTargetDeps(t *testing.T) {
	g := Build(load(t, "task lib {}\ntask app { deps = [lib] }\ntask docs {}\ntask all { deps = [app, docs] }\n"))
	o, err := g.Needed("app")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(o, " ") != "lib app" {
		t.Fatalf("got %v", o)
	}
}

func TestNeededIgnoresCycleElsewhere(t *testing.T) {
	g := Build(load(t, "task app {}\ntask x { deps = [y] }\ntask y { deps = [x] }\n"))
	o, err := g.Needed("app")
	if err != nil || strings.Join(o, " ") != "app" {
		t.Fatalf("got %v, %v", o, err)
	}
	if _, err := g.Order(); err == nil {
		t.Fatal("full order should report the cycle")
	}
}

func TestGlobDependenciesOnDeclaredOutputs(t *testing.T) {
	g := Build(load(t, "task app {\n inputs = [\"src/**/*.go\"]\n outputs = [\"src/own.go\"]\n}\n"+
		"task second { outputs = [\"src/z/deep.go\"] }\n"+
		"task first { outputs = [\"src/root.go\", \"src/another.go\"] }\n"+
		"task unrelated { outputs = [\"src/ignore.txt\"] }\n"))
	got := g.Deps("app")
	if len(got) != 2 || got[0] != (Edge{"second", "src/z/deep.go"}) || got[1] != (Edge{"first", "src/root.go"}) {
		t.Fatalf("unexpected pattern edges: %+v", got)
	}
	if needed, err := g.Needed("app"); err != nil || strings.Join(needed, " ") != "second first app" {
		t.Errorf("required tasks %v, err %v", needed, err)
	}
}

func TestGlobDependenciesRespectExplicitEdgesAndCycles(t *testing.T) {
	g := Build(load(t, "task app {\n deps = [gen]\n inputs = [\"src/*.go\", \"src/**\"]\n}\n"+
		"task gen { outputs = [\"src/x.go\"] }\n"))
	if got := g.Deps("app"); len(got) != 1 || got[0] != (Edge{Dep: "gen"}) {
		t.Errorf("wildcards duplicated or replaced explicit edge: %+v", got)
	}
	got := cycle(t, "task a {\n inputs = [\"**/*.go\"]\n outputs = [\"src/a.txt\"]\n}\n"+
		"task b {\n inputs = [\"src/*.txt\"]\n outputs = [\"src/b.go\"]\n}\n")
	if got != "dependency cycle: a -> b -> a" {
		t.Errorf("cycle: %q", got)
	}
}

func TestProfileGlobEdgesUseTheSelectedArtifactScope(t *testing.T) {
	raw := load(t, `profile debug {}
task gen { outputs = ["{{out}}/deep/generated.txt"] }
task broad { inputs = ["**/*.txt"] }
task local { inputs = ["{{out}}/**/*.txt"] }
`)
	f, err := raw.SelectProfile("debug")
	if err != nil {
		t.Fatal(err)
	}
	g := Build(f)
	if deps := g.Deps("broad"); len(deps) != 0 {
		t.Fatalf("broad pattern inferred generated inputs: %v", deps)
	}
	if deps := g.Deps("local"); len(deps) != 1 || deps[0].Dep != "gen" {
		t.Fatalf("explicit profile pattern deps: %v", deps)
	}
}
