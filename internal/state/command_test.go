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
