package graph

import "testing"

func TestMermaidUsesStableIDsAndEntityEscapes(t *testing.T) {
	d := Drawing{Nodes: []DrawingNode{{Name: "end"}, {Name: "a\"<b>#\n"}, {Name: "gén", Default: true}}}
	want := "flowchart LR\n  n0[\"end\"]\n  n1[\"a#34;#60;b#62;#35;U+000A\"]\n" +
		"  n2[\"gén (default)\"]\n"
	if got := d.Mermaid(); got != want {
		t.Fatalf("Mermaid = %q, want %q", got, want)
	}
}

func TestMermaidDrawsSortedPrerequisitesWithInferredMarker(t *testing.T) {
	d := Drawing{Nodes: []DrawingNode{
		{Name: "app", Prerequisites: []DrawingLink{
			{Dependency: "gen", Inferred: true}, {Dependency: "style"},
		}},
		{Name: "gen"}, {Name: "style"},
	}}
	want := "flowchart LR\n  n0[\"app\"]\n  n1[\"gen\"]\n  n2[\"style\"]\n" +
		"  n1 -. inferred .-> n0\n  n2 --> n0\n"
	if got := d.Mermaid(); got != want {
		t.Fatalf("Mermaid = %q, want %q", got, want)
	}
}
