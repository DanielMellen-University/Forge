package watch

import (
	"context"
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

func TestBadObservationIsReportedOnceAndRestartsQuietWindow(t *testing.T) {
	start := time.Unix(12, 0)
	p := Project{Snapshot: Snapshot{BuildFile: "v1"}}
	var problem error
	builds, reports := 0, 0
	s := New(time.Second, func() (Project, error) { return p, problem }, func(Project) error {
		builds++
		return nil
	}, func(error) { reports++ })
	s.Step(start)
	p.Snapshot.BuildFile = "v2"
	s.Step(start.Add(time.Second))
	problem = errors.New("build file temporarily invalid")
	s.Step(start.Add(2 * time.Second))
	s.Step(start.Add(3 * time.Second))
	problem = nil
	s.Step(start.Add(4 * time.Second))
	if builds != 1 || reports != 1 {
		t.Fatalf("%d builds and %d reports before recovery debounce", builds, reports)
	}
	s.Step(start.Add(5 * time.Second))
	if builds != 2 {
		t.Fatalf("stable repair did not build: %d", builds)
	}
}

func TestRunStopsOnCancellationWithoutWaitingForATick(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	builds, scans := 0, 0
	s := New(0, func() (Project, error) { scans++; return Project{}, nil }, func(Project) error {
		builds++
		cancel()
		return nil
	}, func(err error) { t.Fatal(err) })
	s.Run(ctx, time.Hour)
	s.Run(ctx, time.Hour)
	if builds != 1 || scans != 1 {
		t.Fatalf("got %d builds and %d scans", builds, scans)
	}
}

func TestSourceEditDuringBuildIsNotSwallowed(t *testing.T) {
	p := Project{Snapshot: Snapshot{Inputs: map[string]string{"input": "initial"}}}
	var values []string
	s := New(time.Second, func() (Project, error) { return p, nil }, func(built Project) error {
		values = append(values, built.Snapshot.Inputs["input"])
		p.Snapshot.Inputs = map[string]string{"input": "edited"}
		return nil
	}, func(err error) { t.Fatal(err) })
	now := time.Unix(12, 0)
	s.Step(now)
	s.Step(now.Add(time.Second))
	s.Step(now.Add(2 * time.Second))
	s.Step(now.Add(3 * time.Second))
	if !slices.Equal(values, []string{"initial", "edited"}) {
		t.Fatalf("build observations: %v", values)
	}
}

func TestCancellationDuringScanDoesNotStartABuild(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	scans := 0
	s := New(0, func() (Project, error) {
		scans++
		cancel()
		return Project{}, nil
	}, func(Project) error {
		t.Error("build started after cancellation")
		return nil
	}, func(err error) { t.Fatal(err) })
	s.Run(ctx, time.Hour)
	if scans != 1 {
		t.Fatalf("got %d scans", scans)
	}
}
