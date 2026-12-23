package graph

import "testing"

func TestDrawingTextShowsIsolatedTasksAndDependencies(t *testing.T) {
	g := Build(load(t, "task zeta { deps = [middle, alpha] }\ntask middle {}\ntask alpha {}\n"))
	drawn, err := g.Draw()
	if err != nil {
		t.Fatal(err)
	}
	want := "alpha\n  (no prerequisites)\nmiddle\n  (no prerequisites)\n" +
		"zeta\n  depends on alpha\n  depends on middle\n"
	if got := drawn.Text(); got != want {
		t.Fatalf("text = %q, want %q", got, want)
	}
	if got := (Drawing{}).Text(); got != "No tasks.\n" {
		t.Fatalf("empty text = %q", got)
	}
}
