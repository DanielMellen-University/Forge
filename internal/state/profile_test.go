package state

import (
	"github.com/DanielMellen-University/Forge/internal/buildfile"
	"os"
	"path/filepath"
	"testing"
)

func TestProfileStateFilesDoNotReplaceOrdinaryOrOtherNamedState(t *testing.T) {
	dir := t.TempDir()
	for _, profile := range []string{"", "debug", "release"} {
		saved := New()
		saved.Tasks["app"] = TaskState{Commands: "key-" + profile}
		if err := saved.SaveProfile(dir, profile); err != nil {
			t.Fatal(err)
		}
	}
	for _, profile := range []string{"", "debug", "release"} {
		saved, warn := LoadProfile(dir, profile)
		if warn != "" || saved.Tasks["app"].Commands != "key-"+profile {
			t.Fatalf("%q: state=%+v warning=%q", profile, saved, warn)
		}
	}
	if err := New().SaveProfile(dir, "../escape"); err == nil {
		t.Fatal("invalid scope written")
	}
	if _, err := os.Stat(filepath.Join(dir, DirName, "profiles", "debug", FileName)); err != nil {
		t.Fatal(err)
	}
}

func TestProfileSnapshotDoesNotFingerprintOtherProfileOutputs(t *testing.T) {
	dir := t.TempDir()
	for _, file := range []string{"src/a.txt", "forge-out/debug/data.txt", "forge-out/release/data.txt"} {
		path := filepath.Join(dir, filepath.FromSlash(file))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("sample"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	task := &buildfile.Task{Inputs: []buildfile.Value{{Text: "**/*.txt"}, {Text: "forge-out/debug/*.txt"}}}
	snapshot, err := SnapshotWithScope(dir, task, nil, "forge-out/debug")
	if err != nil || len(snapshot.Inputs) != 2 {
		t.Fatalf("snapshot=%+v err=%v", snapshot, err)
	}
	if _, hasForeign := snapshot.Inputs["forge-out/release/data.txt"]; hasForeign {
		t.Fatal("snapshot included the other profile")
	}
}
