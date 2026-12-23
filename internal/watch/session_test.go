package watch

import (
	"errors"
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

func TestFailedBuildDoesNotStopWatchOrRepeatUnchanged(t *testing.T) {
	p := Project{Snapshot: Snapshot{BuildFile: "v1"}}
	var errorsShown []error
	builds := 0
	cause := errors.New("command failed")
	s := New(0, func() (Project, error) { return p, nil }, func(Project) error {
		builds++
		if builds == 1 {
			return cause
		}
		return nil
	}, func(err error) { errorsShown = append(errorsShown, err) })
	s.Step(time.Time{})
	s.Step(time.Time{})
	p.Snapshot.BuildFile = "v2"
	s.Step(time.Time{})
	if builds != 2 || !slices.Equal(errorsShown, []error{cause}) {
		t.Fatalf("%d builds, errors %v", builds, errorsShown)
	}
}
