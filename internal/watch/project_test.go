package watch

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func write(t *testing.T, dir, path, text string) string {
	t.Helper()
	path = filepath.Join(dir, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadPlanUsesSelectedFileAndTarget(t *testing.T) {
	dir := t.TempDir()
	path := write(t, dir, "nested/alt.build", "default usual\ntask base {}\ntask usual { deps = [base] }\ntask other {}\n")
	p, err := readPlan(path, "")
	if err != nil || p.target != "usual" || p.dir != filepath.Dir(path) || !slices.Equal(p.order, []string{"base", "usual"}) {
		t.Fatalf("default plan: %+v, %v", p, err)
	}
	p, err = readPlan(path, "other")
	if err != nil || !slices.Equal(p.order, []string{"other"}) {
		t.Fatalf("explicit plan: %+v, %v", p, err)
	}
}

func TestReadPlanReportsLocatedGraphErrors(t *testing.T) {
	path := write(t, t.TempDir(), "watch.build", "default a\ntask a { deps = [a] }\n")
	_, err := readPlan(path, "")
	if err == nil || !strings.Contains(err.Error(), "watch.build: dependency cycle: a -> a") {
		t.Fatalf("unlocated cycle error: %v", err)
	}
}
