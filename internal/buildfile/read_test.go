package buildfile

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTemp(t *testing.T, src string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), DefaultName)
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReadValid(t *testing.T) {
	f, err := Read(writeTemp(t, sample))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Tasks) != 2 {
		t.Fatalf("got %d tasks", len(f.Tasks))
	}
}

func TestReadSortsErrors(t *testing.T) {
	_, err := Read(writeTemp(t, "task a {\n  inputs = [\"/abs\"]\n}\ntask a {\n}\n"))
	if err == nil {
		t.Fatal("expected errors")
	}
	errs, ok := err.(Errors)
	if !ok {
		t.Fatalf("got %T: %v", err, err)
	}
	if len(errs) != 2 || errs[0].Pos.Line != 2 || errs[1].Pos.Line != 4 {
		t.Fatalf("errors not in file order: %v", err)
	}
}

func TestReadMissingFile(t *testing.T) {
	if _, err := Read(filepath.Join(t.TempDir(), "nope.build")); err == nil {
		t.Fatal("expected an error for a missing file")
	}
}
