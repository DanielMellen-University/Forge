package run

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
	"github.com/DanielMellen-University/Forge/internal/state"
)

func TestBuildRejectsUnsafeProfileOutputBeforeAnyRun(t *testing.T) {
	file, err := buildfile.ParseValidated("p.build", []byte(`profile debug {}
task unsafe {
    outputs = ["shared.bin"]
    command = ["never-start-this-placeholder"]
}
`))
	if err != nil {
		t.Fatal(err)
	}
	active, err := file.SelectProfile("debug")
	if err != nil {
		t.Fatal(err)
	}
	runner := Runner{Dir: t.TempDir()}
	if ran, err := runner.Build(active, "unsafe"); err == nil || len(ran) != 0 {
		t.Fatalf("unsafe profile build ran=%v err=%v", ran, err)
	}
}

func TestCacheKeyIncludesNamedProfileEvenForIdenticalCommandAndOutput(t *testing.T) {
	runner := Runner{}
	task := &buildfile.Task{Name: "app", Outputs: []buildfile.Value{{Text: "same"}}}
	before := state.TaskState{Commands: "identical"}
	normal := runner.cacheKey(task, before, "")
	debug := runner.cacheKey(task, before, "debug")
	release := runner.cacheKey(task, before, "release")
	if normal == "" || normal == debug || normal == release || debug == release {
		t.Fatal("cache key scopes are not distinct")
	}
}

func TestProfileRejectsOutputDirectoryAliasingOtherProfile(t *testing.T) {
	file, err := buildfile.ParseValidated("p.build", []byte(`profile debug {}
profile release {}
task app {
    outputs = ["{{out}}/artifact"]
    command = ["not-a-real-command"]
}
`))
	if err != nil {
		t.Fatal(err)
	}
	active, err := file.SelectProfile("debug")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	release := filepath.Join(dir, "forge-out", "release")
	if err := os.MkdirAll(release, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(release, filepath.Join(dir, "forge-out", "debug")); err != nil {
		t.Skipf("directory symlinks not available: %v", err)
	}
	existing := filepath.Join(release, "artifact")
	if err := os.WriteFile(existing, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := Runner{Dir: dir}
	if _, err := r.Build(active, "app"); err == nil || !strings.Contains(err.Error(), "symbolic link") {
		t.Fatalf("build alias check: %v", err)
	}
	data, err := os.ReadFile(existing)
	if err != nil || string(data) != "keep" {
		t.Fatalf("release artifact changed: %q, %v", data, err)
	}
}
