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
