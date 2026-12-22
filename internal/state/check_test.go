package state

import "testing"

func ts(cmd string, in, out map[string]string) TaskState {
	if in == nil {
		in = map[string]string{}
	}
	if out == nil {
		out = map[string]string{}
	}
	return TaskState{Commands: cmd, Inputs: in, Outputs: out}
}

func TestCheck(t *testing.T) {
	saved := ts("c", map[string]string{"a.txt": "h1", "b.txt": "h2"}, map[string]string{"out": "o1"})
	cases := []struct {
		name     string
		saved    *TaskState
		now      TaskState
		upstream string
		want     string
	}{
		{"up to date", &saved, saved, "", ""},
		{"no record", nil, saved, "", ReasonNoRecord},
		{"command changed", &saved, ts("d", saved.Inputs, saved.Outputs), "", ReasonCommand},
		{"input changed", &saved, ts("c", map[string]string{"a.txt": "h1", "b.txt": "x"}, saved.Outputs), "", ReasonInputChanged + "b.txt"},
		{"input removed", &saved, ts("c", map[string]string{"a.txt": "h1"}, saved.Outputs), "", ReasonInputs},
		{"input added", &saved, ts("c", map[string]string{"a.txt": "h1", "b.txt": "h2", "c.txt": "h3"}, saved.Outputs), "", ReasonInputs},
		{"input missing", &saved, ts("c", map[string]string{"a.txt": Missing, "b.txt": "h2"}, saved.Outputs), "", ReasonInputMissing + "a.txt"},
		{"output missing", &saved, ts("c", saved.Inputs, map[string]string{"out": Missing}), "", ReasonOutputMissing + "out"},
		{"output changed", &saved, ts("c", saved.Inputs, map[string]string{"out": "o2"}), "", ReasonOutputChanged + "out"},
		{"output list changed", &saved, ts("c", saved.Inputs, map[string]string{"other": "o1"}), "", ReasonOutputs},
		{"upstream rebuilt", &saved, saved, "gen", ReasonUpstream + "gen"},
		{"command before upstream", &saved, ts("d", saved.Inputs, saved.Outputs), "gen", ReasonCommand},
	}
	for _, c := range cases {
		if got := Check(c.saved, c.now, c.upstream); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestCheckNoInputsOrOutputs(t *testing.T) {
	saved := ts("c", nil, nil)
	if got := Check(&saved, ts("c", nil, nil), ""); got != "" {
		t.Fatalf("got %q", got)
	}
	if got := Check(&saved, ts("d", nil, nil), ""); got != ReasonCommand {
		t.Fatalf("got %q", got)
	}
	if got := Check(&saved, ts("c", nil, nil), "dep"); got != ReasonUpstream+"dep" {
		t.Fatalf("got %q", got)
	}
}

func TestCheckInputMissingBothTimes(t *testing.T) {
	saved := ts("c", map[string]string{"opt.txt": Missing}, nil)
	if got := Check(&saved, saved, ""); got != "" {
		t.Fatalf("got %q", got)
	}
	appeared := ts("c", map[string]string{"opt.txt": "h"}, nil)
	if got := Check(&saved, appeared, ""); got != ReasonInputChanged+"opt.txt" {
		t.Fatalf("got %q", got)
	}
}

func TestCheckOutputMissingBothTimes(t *testing.T) {
	saved := ts("c", nil, map[string]string{"out": Missing})
	if got := Check(&saved, saved, ""); got != ReasonOutputMissing+"out" {
		t.Fatalf("got %q", got)
	}
}

func TestCheckNilMapsMatchEmpty(t *testing.T) {
	saved := TaskState{Commands: "c"}
	if got := Check(&saved, ts("c", nil, nil), ""); got != "" {
		t.Fatalf("got %q", got)
	}
}
