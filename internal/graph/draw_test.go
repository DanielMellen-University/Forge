package graph

import (
	"reflect"
	"testing"
)

func TestDrawSortedNodesWithoutChangingDeclarationOrder(t *testing.T) {
	g := Build(load(t, "default zeta\ntask zeta {}\ntask alpha {}\ntask middle {}\n"))
	want := []DrawingNode{{Name: "alpha"}, {Name: "middle"}, {Name: "zeta", Default: true}}
	if got := g.Draw().Nodes; !reflect.DeepEqual(got, want) {
		t.Fatalf("nodes = %+v, want %+v", got, want)
	}
	if got := g.Tasks(); !reflect.DeepEqual(got, []string{"zeta", "alpha", "middle"}) {
		t.Fatalf("drawing changed graph order: %v", got)
	}
}

func TestDrawSortedExplicitAndInferredEdges(t *testing.T) {
	g := Build(load(t, `task gen { outputs = ["obj/private-name.txt"] }
task touch { outputs = ["touched.out"] }
task a {}
task app {
    deps = [touch, a]
    inputs = ["./obj//private-name.txt", "touched.out"]
}
`))
	want := []DrawingLink{{Dependency: "a"}, {Dependency: "gen", Inferred: true}, {Dependency: "touch"}}
	if got := g.Draw().Nodes[1].Prerequisites; !reflect.DeepEqual(got, want) {
		t.Fatalf("edges = %+v, want %+v", got, want)
	}
	if got := g.Deps("app"); len(got) != 3 || got[0].Dep != "touch" || got[2].Input != "obj/private-name.txt" {
		t.Fatalf("drawing changed source edges: %+v", got)
	}
}
