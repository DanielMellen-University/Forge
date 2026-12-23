package state

import (
	"testing"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
)

func parseTask(t *testing.T, body string) *buildfile.Task {
	t.Helper()
	f, err := buildfile.Parse("t.build", []byte("task t {\n"+body+"\n}\n"))
	if err != nil {
		t.Fatal(err)
	}
	return f.Tasks[0]
}

func TestCommandHashStable(t *testing.T) {
	a := CommandHash(parseTask(t, `command = ["go", "build", "."]`))
	b := CommandHash(parseTask(t, `command = [go, build, "."]`))
	if a != b {
		t.Fatal("same commands hashed differently")
	}
	if len(a) != 64 {
		t.Fatalf("hash length %d", len(a))
	}
}

func TestCommandHashChanges(t *testing.T) {
	base := CommandHash(parseTask(t, `command = ["go", "build", "."]`))
	cases := map[string]string{
		"argument changed": `command = ["go", "build", "./src"]`,
		"argument order":   `command = ["go", ".", "build"]`,
		"extra command":    "command = [\"go\", \"build\", \".\"]\n  command = [\"go\", \"vet\"]",
		"split argument":   `command = ["go build", "."]`,
		"no commands":      "",
	}
	for name, body := range cases {
		if got := CommandHash(parseTask(t, body)); got == base {
			t.Errorf("%s: hash unchanged", name)
		}
	}
}

func TestCommandHashNoCommands(t *testing.T) {
	a := CommandHash(parseTask(t, ""))
	b := CommandHash(parseTask(t, "inputs = [\"x\"]"))
	if a != b {
		t.Fatal("tasks without commands should hash the same")
	}
}

func TestExecutionHashTracksExplicitAssignmentsWithoutChangingLegacyCommandHash(t *testing.T) {
	task := &buildfile.Task{Commands: []buildfile.Command{{Args: []buildfile.Value{{Text: "compiler"}}}}}
	old := CommandHash(task)
	if got := ExecutionHash(task, nil); got != old {
		t.Fatalf("no-environment digest changed: %s != %s", got, old)
	}
	a := ExecutionHash(task, []string{"A=a=b", "Z="})
	b := ExecutionHash(task, []string{"Z=", "A=a=b"})
	if a != b {
		t.Fatalf("environment order changed digest: %s != %s", a, b)
	}
	for _, env := range [][]string{{"A=a=b"}, {"A=a", "Z=b"}, {"a=a=b", "Z="}, {"A=a=b", "Z= "}, nil} {
		if ExecutionHash(task, env) == a {
			t.Fatalf("different assignment set %q matched digest", env)
		}
	}
}
