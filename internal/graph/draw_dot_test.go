package graph

import "testing"

func TestDOTNodeIDsAreIndependentOfTaskNames(t *testing.T) {
	d := Drawing{Nodes: []DrawingNode{{Name: "end"}, {Name: "graph"}, {Name: "gén", Default: true}}}
	want := "digraph forge {\n  rankdir=LR;\n" +
		"  n0 [label=\"end\"];\n  n1 [label=\"graph\"];\n  n2 [label=\"gén (default)\"];\n}\n"
	if got := d.DOT(); got != want {
		t.Fatalf("DOT = %q, want %q", got, want)
	}
}

func TestDOTLabelsEscapeSyntaxAndControls(t *testing.T) {
	if got, want := dotLabel("a\"\\\n\x1b"), `"a\"\\U+000AU+001B"`; got != want {
		t.Fatalf("label = %q, want %q", got, want)
	}
}

func TestDOTDrawsPrerequisitesTowardDependents(t *testing.T) {
	d := Drawing{Nodes: []DrawingNode{
		{Name: "app", Prerequisites: []DrawingLink{
			{Dependency: "codegen", Inferred: true}, {Dependency: "style"}, {Dependency: "not-in-drawing"},
		}},
		{Name: "codegen"}, {Name: "style"},
	}}
	want := "digraph forge {\n  rankdir=LR;\n  n0 [label=\"app\"];\n" +
		"  n1 [label=\"codegen\"];\n  n2 [label=\"style\"];\n" +
		"  n1 -> n0 [style=dashed, label=\"inferred\"];\n  n2 -> n0;\n}\n"
	if got := d.DOT(); got != want {
		t.Fatalf("DOT = %q, want %q", got, want)
	}
}
