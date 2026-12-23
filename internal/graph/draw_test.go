package graph

import (
	"errors"
	"reflect"
	"testing"
)

func TestDrawSortedNodesWithoutChangingDeclarationOrder(t *testing.T) {
	g := Build(load(t, "default zeta\ntask zeta {}\ntask alpha {}\ntask middle {}\n"))
	want := []DrawingNode{{Name: "alpha"}, {Name: "middle"}, {Name: "zeta", Default: true}}
	drawn, err := g.Draw()
	if err != nil {
		t.Fatal(err)
	}
	if got := drawn.Nodes; !reflect.DeepEqual(got, want) {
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
	drawn, err := g.Draw()
	if err != nil {
		t.Fatal(err)
	}
	if got := drawn.Nodes[1].Prerequisites; !reflect.DeepEqual(got, want) {
		t.Fatalf("edges = %+v, want %+v", got, want)
	}
	if got := g.Deps("app"); len(got) != 3 || got[0].Dep != "touch" || got[2].Input != "obj/private-name.txt" {
		t.Fatalf("drawing changed source edges: %+v", got)
	}
}

func TestDrawPreservesExistingCyclePath(t *testing.T) {
	g := Build(load(t, `task zeta {
    deps = [alpha]
    outputs = ["from-zeta.txt"]
}
task alpha {
    inputs = ["from-zeta.txt"]
}
`))
	drawn, err := g.Draw()
	var cycle *CycleError
	if !errors.As(err, &cycle) || len(drawn.Nodes) != 0 {
		t.Fatalf("draw = %+v, err = %v", drawn, err)
	}
	_, orderErr := g.Order()
	if orderErr == nil || err.Error() != orderErr.Error() || err.Error() != "dependency cycle: zeta -> alpha -> zeta" {
		t.Fatalf("draw error = %v, order error = %v", err, orderErr)
	}
}

func TestDrawForIncludesOnlyTransitivePrerequisites(t *testing.T) {
	g := Build(load(t, `task unrelated { deps = [unrelated] }
default final
task final { deps = [one, two] }
task two { deps = [shared] }
task one { deps = [shared] }
task shared {}
`))
	drawn, err := g.DrawFor("final")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, node := range drawn.Nodes {
		names = append(names, node.Name)
	}
	if want := []string{"final", "one", "shared", "two"}; !reflect.DeepEqual(names, want) {
		t.Fatalf("names = %v, want %v", names, want)
	}
	if !drawn.Nodes[0].Target || !drawn.Nodes[0].Default {
		t.Fatalf("selected default task not marked: %+v", drawn.Nodes[0])
	}
	if _, err := g.Draw(); err == nil {
		t.Fatal("whole graph should report unrelated cycle")
	}
	if _, err := g.DrawFor("missing"); !errors.As(err, new(*UnknownDrawingTarget)) {
		t.Fatalf("missing target: %v", err)
	}
}
