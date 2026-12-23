package run

import (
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
