package state

import (
	"reflect"
	"strings"
	"testing"
)

func TestSnapshotHashesInputsAndOutputs(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "src/main.go", "abc")
	tk := parseTask(t, "inputs = [\"./src/main.go\"]\n  outputs = [\"bin/app\"]\n  command = [\"go\", \"build\"]")
	s, err := Snapshot(dir, tk)
	if err != nil {
		t.Fatal(err)
	}
	wantIn := map[string]string{"src/main.go": "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"}
	wantOut := map[string]string{"bin/app": Missing}
	if !reflect.DeepEqual(s.Inputs, wantIn) || !reflect.DeepEqual(s.Outputs, wantOut) {
		t.Fatalf("inputs %v, outputs %v", s.Inputs, s.Outputs)
	}
	if s.Commands != CommandHash(tk) {
		t.Fatal("command hash differs")
	}
}

func TestSnapshotNoInputsOrOutputs(t *testing.T) {
	s, err := Snapshot(t.TempDir(), parseTask(t, "command = [\"echo\"]"))
	if err != nil {
		t.Fatal(err)
	}
	if s.Inputs == nil || s.Outputs == nil || len(s.Inputs) != 0 || len(s.Outputs) != 0 {
		t.Fatalf("inputs %v, outputs %v", s.Inputs, s.Outputs)
	}
}

func TestSnapshotDirectoryInput(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "src/keep", "")
	_, err := Snapshot(dir, parseTask(t, "inputs = [\"src\"]"))
	if err == nil || !strings.Contains(err.Error(), "is a directory") {
		t.Fatalf("err %v", err)
	}
}

func TestNewState(t *testing.T) {
	s := New()
	if s.Version != Version || s.Tasks == nil || len(s.Tasks) != 0 {
		t.Fatalf("new state %+v", s)
	}
}

func TestSnapshotWithEnvironmentChangesIncrementalReason(t *testing.T) {
	dir := t.TempDir()
	task := parseTask(t, "")
	a, err := SnapshotWithEnvironment(dir, task, []string{"MODE=one"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := SnapshotWithEnvironment(dir, task, []string{"MODE=two"})
	if err != nil {
		t.Fatal(err)
	}
	if reason := Check(&a, b, ""); reason != ReasonCommand {
		t.Fatalf("environment-only change reason = %q, want %q", reason, ReasonCommand)
	}
}
