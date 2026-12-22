package state

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func sample() *State {
	s := New()
	s.Tasks["app"] = TaskState{
		Commands: "c0",
		Inputs:   map[string]string{"src/main.go": "aa"},
		Outputs:  map[string]string{"bin/app": "bb"},
	}
	return s
}

func TestSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	if err := sample().Save(dir); err != nil {
		t.Fatal(err)
	}
	got, warn := Load(dir)
	if warn != "" {
		t.Fatalf("warning %q", warn)
	}
	if !reflect.DeepEqual(got, sample()) {
		t.Fatalf("got %+v", got)
	}
	data, err := os.ReadFile(filepath.Join(dir, ".forge", "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "\\") {
		t.Fatalf("state contains backslashes: %s", data)
	}
}

func TestSaveReplacesOldState(t *testing.T) {
	dir := t.TempDir()
	if err := sample().Save(dir); err != nil {
		t.Fatal(err)
	}
	s := sample()
	s.Tasks["app"] = TaskState{Commands: "c1", Inputs: map[string]string{}, Outputs: map[string]string{}}
	if err := s.Save(dir); err != nil {
		t.Fatal(err)
	}
	got, _ := Load(dir)
	if got.Tasks["app"].Commands != "c1" {
		t.Fatalf("got %+v", got)
	}
	entries, err := os.ReadDir(filepath.Join(dir, DirName))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != FileName {
		t.Fatalf("leftover files in %s: %v", DirName, entries)
	}
}

func TestLoadMissing(t *testing.T) {
	got, warn := Load(t.TempDir())
	if warn != "" || len(got.Tasks) != 0 {
		t.Fatalf("got %+v, warning %q", got, warn)
	}
}

func TestLoadCorrupt(t *testing.T) {
	for name, content := range map[string]string{
		"truncated": `{"version": 1, "tasks": {`,
		"not json":  "garbage",
		"empty":     "",
	} {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, DirName), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(Path(dir), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		got, warn := Load(dir)
		if len(got.Tasks) != 0 || !strings.Contains(warn, "ignoring corrupt build state .forge/state.json") {
			t.Errorf("%s: got %+v, warning %q", name, got, warn)
		}
	}
}

func TestLoadOtherVersion(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, DirName), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(Path(dir), []byte(`{"version": 99, "tasks": {"a": {}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, warn := Load(dir)
	if len(got.Tasks) != 0 || !strings.Contains(warn, "version 99") {
		t.Fatalf("got %+v, warning %q", got, warn)
	}
}

func TestLoadUnreadable(t *testing.T) {
	dir := t.TempDir()
	// A folder where the state file should be cannot be read as a file.
	if err := os.MkdirAll(Path(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	got, warn := Load(dir)
	if len(got.Tasks) != 0 || !strings.Contains(warn, "cannot read build state") {
		t.Fatalf("got %+v, warning %q", got, warn)
	}
}
