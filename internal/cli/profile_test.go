package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildUnknownProfileDoesNotRunOrCreateState(t *testing.T) {
	dir := writeBuild(t, `default app
profile debug {}
task app { command = ["never-start-this-placeholder"] }
`)
	for _, args := range [][]string{
		{"build", "--profile", "missing"},
		{"build", "--profile="},
	} {
		code, out, stderr := run(t, dir, args...)
		if code != ExitUsage || out != "" ||
			!(strings.Contains(stderr, "unknown profile") || strings.Contains(stderr, "needs a declared profile")) {
			t.Fatalf("%v: code %d stdout %q stderr %q", args, code, out, stderr)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, ".forge")); !os.IsNotExist(err) {
		t.Fatalf("invalid selection created build state: %v", err)
	}
}

func TestOrderAndGraphInspectSelectedProfileWithoutStateMutation(t *testing.T) {
	dir := writeBuild(t, `default dev
profile release { default ship }
task gen { outputs = ["{{out}}/item.txt"] }
task dev { inputs = ["{{out}}/item.txt"] }
task ship { inputs = ["{{out}}/item.txt"] }
`)
	code, out, stderr := run(t, dir, "order", "--profile", "release")
	if code != ExitOK || out != "gen\nship\n" || stderr != "" {
		t.Fatalf("order: code %d stdout %q stderr %q", code, out, stderr)
	}
	code, out, stderr = run(t, dir, "graph", "--profile=release")
	if code != ExitOK || stderr != "" || !strings.Contains(out, "ship (default)") ||
		strings.Contains(out, "dev (default)") || !strings.Contains(out, "depends on gen (inferred)") {
		t.Fatalf("graph: code %d stdout %q stderr %q", code, out, stderr)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 || files[0].Name() != "forge.build" {
		t.Fatalf("inspection modified project: %v, %v", files, err)
	}
}

func TestWatchRejectsUnknownProfileBeforeWatching(t *testing.T) {
	dir := writeBuild(t, "profile debug {}\ntask app {}\n")
	code, out, stderr := run(t, dir, "watch", "app", "--profile=missing")
	if code != ExitUsage || out != "" || !strings.Contains(stderr, "unknown profile") ||
		strings.Contains(stderr, "watching") {
		t.Fatalf("watch: code %d stdout %q stderr %q", code, out, stderr)
	}
}

func TestBuildProfilesKeepOutputsStateAndCacheIndependent(t *testing.T) {
	dir := writeBuild(t, `default app
setting mode = synthetic-baseline
profile debug {
    setting mode = synthetic-debug-setting
    env COLOR = synthetic-blue
}
profile release {
    setting mode = synthetic-release-setting
    env COLOR = synthetic-gold
}
task app {
    outputs = ["{{out}}/mode.txt", "{{out}}/color.txt"]
    env MODE = setting mode
    env COLOR = synthetic-neutral
    command = [`+helper("touch", "{{out}}/mode.txt")+`]
    command = [`+helper("envwrite", "MODE", "{{out}}/mode.txt")+`]
    command = [`+helper("envwrite", "COLOR", "{{out}}/color.txt")+`]
}
`)
	debugArgs := []string{"build", "app", "--profile", "debug", "--set=mode=synthetic-cli-wins"}
	releaseArgs := []string{"build", "--profile=release"}
	assertRun := func(args []string, status string) {
		t.Helper()
		code, out, stderr := run(t, dir, args...)
		if code != ExitOK || !strings.Contains(stderr, status) || strings.Contains(out+stderr, "synthetic-") {
			t.Fatalf("%v: code=%d stdout=%q stderr=%q, want %q without values", args, code, out, stderr, status)
		}
	}
	assertValue := func(profile, file, want string) {
		t.Helper()
		got, err := os.ReadFile(filepath.Join(dir, "forge-out", profile, file))
		if err != nil || string(got) != want {
			t.Fatalf("%s/%s: got %q, %v, want %q", profile, file, got, err, want)
		}
	}
	assertRun(debugArgs, "running app")
	assertRun(releaseArgs, "running app")
	assertValue("debug", "mode.txt", "synthetic-cli-wins")
	assertValue("debug", "color.txt", "synthetic-blue")
	assertValue("release", "mode.txt", "synthetic-release-setting")
	assertValue("release", "color.txt", "synthetic-gold")
	assertRun(debugArgs, "up to date")
	if err := os.Remove(filepath.Join(dir, "forge-out", "debug", "mode.txt")); err != nil {
		t.Fatal(err)
	}
	assertRun(debugArgs, "restored from cache")
	assertValue("debug", "mode.txt", "synthetic-cli-wins")
	assertValue("release", "mode.txt", "synthetic-release-setting")
	assertRun([]string{"build"}, "running app")
	assertValue("default", "mode.txt", "synthetic-baseline")
	assertValue("default", "color.txt", "synthetic-neutral")
	assertRun(releaseArgs, "up to date")
	for _, path := range []string{"state.json", "profiles/debug/state.json", "profiles/release/state.json"} {
		saved, err := os.ReadFile(filepath.Join(dir, ".forge", filepath.FromSlash(path)))
		if err != nil || strings.Contains(string(saved), "synthetic-") {
			t.Fatalf("%s missing or exposed cleartext settings: %v", path, err)
		}
	}
}

func TestProfileDefaultChangesCommandSelectionAndExplicitTargetWins(t *testing.T) {
	dir := writeBuild(t, `default dev
profile debug { default dev }
profile release { default package }
task dev {
    outputs = ["{{out}}/development.txt"]
    command = [`+helper("touch", "{{out}}/development.txt")+`]
}
task package {
    outputs = ["{{out}}/package.txt"]
    command = [`+helper("touch", "{{out}}/package.txt")+`]
}
`)
	for _, step := range []struct {
		args         []string
		task, output string
	}{
		{[]string{"build", "--profile", "debug"}, "dev", "debug/development.txt"},
		{[]string{"build", "--profile", "release"}, "package", "release/package.txt"},
		{[]string{"build", "dev", "--profile", "release"}, "dev", "release/development.txt"},
	} {
		code, _, stderr := run(t, dir, step.args...)
		if code != ExitOK || !strings.Contains(stderr, "running "+step.task) {
			t.Fatalf("%v: code=%d stderr=%q", step.args, code, stderr)
		}
		if _, err := os.Stat(filepath.Join(dir, "forge-out", filepath.FromSlash(step.output))); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "forge-out", "debug", "package.txt")); !os.IsNotExist(err) {
		t.Fatalf("release root ran in debug: %v", err)
	}
}

func TestNamedProfileRejectsUnsafePrerequisiteBeforeAnyWrites(t *testing.T) {
	dir := writeBuild(t, `profile debug { default app }
task app {
    deps = [unsafe]
    outputs = ["{{out}}/app.txt"]
    command = [`+helper("touch", "{{out}}/app.txt")+`]
}
task unsafe {
    outputs = ["shared.txt"]
    command = [`+helper("touch", "shared.txt")+`]
}
`)
	code, out, stderr := run(t, dir, "build", "--profile", "debug")
	if code != ExitError || out != "" || !strings.Contains(stderr, "task \"unsafe\" must declare its outputs under {{out}}/") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, stderr)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "forge.build" {
		t.Fatalf("invalid profile wrote data: %v, %v", entries, err)
	}
	// The ordinary build still allows an ordinary output path.
	code, _, stderr = run(t, dir, "build", "unsafe")
	if code != ExitOK {
		t.Fatalf("ordinary build: code=%d stderr=%q", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, "shared.txt")); err != nil {
		t.Fatal(err)
	}
}
