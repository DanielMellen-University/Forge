package watch

import (
	"slices"
	"testing"
	"time"
)

func TestSessionBuildsTheObservedPlan(t *testing.T) {
	start := time.Unix(12, 0)
	p := Project{Snapshot: Snapshot{BuildFile: "one"}, Target: "first"}
	var built []string
	s := New(time.Second, func() (Project, error) { return p, nil }, func(got Project) error {
		built = append(built, got.Target)
		return nil
	}, func(err error) { t.Fatal(err) })
	s.Step(start)
	p = Project{Snapshot: Snapshot{BuildFile: "two"}, Target: "second"}
	s.Step(start.Add(time.Second))
	s.Step(start.Add(2 * time.Second))
	s.Step(start.Add(3 * time.Second))
	if !slices.Equal(built, []string{"first", "second"}) {
		t.Fatalf("built %v", built)
	}
}
