package run

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTaskEnvironmentIsLocalAndNotLogged(t *testing.T) {
	const key = "FORGE_TEST_LABEL"
	const inherited = "ambient-value"
	const sample = "task-only-marker=one"
	t.Setenv(key, inherited)
	t.Setenv("FORGE_TEST_INHERITED", "keep-me")
	dir := t.TempDir()
	var stdout, stderr bytes.Buffer
	r := &Runner{Dir: dir, Stdout: &stdout, Stderr: &stderr}
	tk := task(t, "env "+key+" = "+quote(sample)+
		"\ncommand = ["+helper("envwrite", key, "value.txt")+"]"+
		"\ncommand = ["+helper("envwrite", "FORGE_TEST_INHERITED", "inherited.txt")+"]")
	if err := r.Task(tk); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{"value.txt": sample, "inherited.txt": "keep-me"} {
		got, err := os.ReadFile(filepath.Join(dir, path))
		if err != nil || string(got) != want {
			t.Fatalf("%s = %q, %v; want %q", path, got, err, want)
		}
	}
	if os.Getenv(key) != inherited {
		t.Fatal("runner mutated its own environment")
	}
	if strings.Contains(stdout.String()+stderr.String(), sample) {
		t.Fatal("runner printed assignment value")
	}
}
