package state

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
)

func TestSnapshotRecordsExpandedInputHashes(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "src", "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"src/a.go", "src/nested/b.go", "src/c.txt"} {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(p)), []byte(p), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	f, err := buildfile.Parse("forge.build", []byte("task app {\n  inputs = [\"src/**/*.go\", \"missing.txt\"]\n  outputs = [\"out.txt\"]\n}\n"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := Snapshot(dir, f.Task("app"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Inputs) != 3 || got.Inputs["missing.txt"] != Missing {
		t.Fatalf("unexpected input hashes: %+v", got.Inputs)
	}
	for _, p := range []string{"src/a.go", "src/nested/b.go"} {
		want, err := HashFile(dir, p)
		if err != nil || got.Inputs[p] != want || want == Missing {
			t.Errorf("%s hash %q, want %q (%v)", p, got.Inputs[p], want, err)
		}
	}
	if len(got.Outputs) != 1 || got.Outputs["out.txt"] != Missing {
		t.Errorf("output hashing changed: %+v", got.Outputs)
	}
}
