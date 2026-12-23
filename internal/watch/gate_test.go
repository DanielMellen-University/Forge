package watch

import "testing"

func TestInitialSnapshotRunsOnlyOnce(t *testing.T) {
	var g gate
	if !g.accept(Snapshot{BuildFile: "build", Inputs: map[string]string{"a": "1", "b": "2"}}) {
		t.Fatal("initial snapshot must build")
	}
	if g.accept(Snapshot{BuildFile: "build", Inputs: map[string]string{"b": "2", "a": "1"}}) {
		t.Fatal("same content must not rebuild")
	}
	if !g.accept(Snapshot{BuildFile: "edited", Inputs: map[string]string{"a": "1", "b": "2"}}) {
		t.Fatal("changed build file must rebuild")
	}
}
