package watch

import (
	"testing"
	"time"
)

func TestInitialSnapshotRunsOnlyOnce(t *testing.T) {
	var g gate
	if !g.accept(time.Time{}, Snapshot{BuildFile: "build", Inputs: map[string]string{"a": "1", "b": "2"}}) {
		t.Fatal("initial snapshot must build")
	}
	if g.accept(time.Time{}, Snapshot{BuildFile: "build", Inputs: map[string]string{"b": "2", "a": "1"}}) {
		t.Fatal("same content must not rebuild")
	}
	if !g.accept(time.Time{}, Snapshot{BuildFile: "edited", Inputs: map[string]string{"a": "1", "b": "2"}}) {
		t.Fatal("changed build file must rebuild")
	}
}

func TestWatchWaitsForQuietPeriod(t *testing.T) {
	start := time.Unix(12, 0)
	g := gate{quiet: 200 * time.Millisecond}
	g.accept(start, Snapshot{Inputs: map[string]string{"a": "1"}})
	changed := Snapshot{Inputs: map[string]string{"a": "2"}}
	if g.accept(start, changed) || g.accept(start.Add(199*time.Millisecond), changed) {
		t.Fatal("early rebuild")
	}
	if !g.accept(start.Add(200*time.Millisecond), changed) {
		t.Fatal("stable change must rebuild at the quiet boundary")
	}
	if g.accept(start.Add(time.Second), changed) {
		t.Fatal("stable change ran twice")
	}
}
