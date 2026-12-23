package cache

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/DanielMellen-University/Forge/internal/state"
)

func snap(commands string, inputs map[string]string) state.TaskState {
	return state.TaskState{Commands: commands, Inputs: inputs, Outputs: map[string]string{}}
}

func TestKeyStableAndSensitive(t *testing.T) {
	base := snap("cmd1", map[string]string{"a.txt": "hash-a", "b.txt": "hash-b"})
	key := Key("app", base, []string{"bin/app"})
	if key == "" || len(key) != 64 {
		t.Fatalf("key %q", key)
	}
	// Same contents in a different map order give the same key.
	same := snap("cmd1", map[string]string{"b.txt": "hash-b", "a.txt": "hash-a"})
	if Key("app", same, []string{"./bin/app"}) != key {
		t.Fatal("equivalent snapshot gave a different key")
	}
	cases := map[string]string{
		"command": Key("app", snap("cmd2", base.Inputs), []string{"bin/app"}),
		"input":   Key("app", snap("cmd1", map[string]string{"a.txt": "other", "b.txt": "hash-b"}), []string{"bin/app"}),
		"added":   Key("app", snap("cmd1", map[string]string{"a.txt": "hash-a", "b.txt": "hash-b", "c.txt": "hash-c"}), []string{"bin/app"}),
		"output":  Key("app", base, []string{"bin/other"}),
		"task":    Key("lib", base, []string{"bin/app"}),
		"extra":   Key("app", base, []string{"bin/app"}, "profile=release"),
	}
	for name, other := range cases {
		if other == key {
			t.Fatalf("%s change kept the same key", name)
		}
	}
}

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
