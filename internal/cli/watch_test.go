package cli

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestParseWatchAcceptsTaskAndFlagsAnywhere(t *testing.T) {
	args := []string{"app", "-f", "dev.build", "--poll", "1s", "--debounce=400ms", "-j", "1"}
	opts, done, code := parseWatch(args, io.Discard)
	want := watchOptions{file: "dev.build", target: "app", jobs: 1, poll: time.Second, quiet: 400 * time.Millisecond}
	if done || code != ExitOK || !reflect.DeepEqual(opts, want) {
		t.Fatalf("options %+v, done=%v, code=%d; want %+v", opts, done, code, want)
	}
}

func TestParseWatchRejectsInvalidArguments(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--poll", "0s"}, "must be positive"},
		{[]string{"--debounce", "-1ms"}, "must be 0 or more"},
		{[]string{"-j", "-1"}, "must be 0 or more"},
		{[]string{"one", "two"}, "expected at most one task"},
	} {
		var log bytes.Buffer
		_, done, code := parseWatch(tc.args, &log)
		if !done || code != ExitUsage || !strings.Contains(log.String(), tc.want) {
			t.Errorf("%v: code=%d, output=%q", tc.args, code, log.String())
		}
	}
}

func TestWatchHelpIsDispatchedWithoutStartingWatch(t *testing.T) {
	var errlog bytes.Buffer
	code := Run([]string{"watch", "-h"}, io.Discard, &errlog)
	if code != ExitOK || !strings.Contains(errlog.String(), "Usage of watch") || !strings.Contains(errlog.String(), "debounce") {
		t.Fatalf("code=%d output=%q", code, errlog.String())
	}
}

func TestWatchBuildsChangedDependenciesAndSkipsUnrelatedTasks(t *testing.T) {
	dir := writeBuild(t, "default app\n"+
		"task app {\n deps = [dep]\n command = ["+helper("append", "log.txt", "app")+"]\n}\n"+
		"task dep {\n inputs = [\"a.txt\"]\n command = ["+helper("append", "log.txt", "dep")+"]\n}\n"+
		"task other {\n inputs = [\"other.txt\"]\n command = ["+helper("append", "log.txt", "other")+"]\n}\n")
	var output bytes.Buffer
	s := newWatchSession(watchOptions{file: filepath.Join(dir, "forge.build"), jobs: 1}, io.Discard, &output)
	writeFile(t, dir, "a.txt", "one")
	s.Step(time.Time{})
	writeFile(t, dir, "other.txt", "ignore this")
	s.Step(time.Time{})
	writeFile(t, dir, "a.txt", "two")
	s.Step(time.Time{})
	if got := readLog(t, dir); got != "dep\napp\ndep\napp\n" {
		t.Fatalf("rebuild log %q; forge output %s", got, output.String())
	}
}

func TestWatchDebouncesRealFileSaveWithoutSleeping(t *testing.T) {
	dir := writeBuild(t, "default app\ntask app {\n inputs = [\"a.txt\"]\n command = ["+helper("append", "log.txt", "app")+"]\n}\n")
	var output bytes.Buffer
	s := newWatchSession(watchOptions{file: filepath.Join(dir, "forge.build"), quiet: 100 * time.Millisecond}, io.Discard, &output)
	start := time.Unix(123, 0)
	writeFile(t, dir, "a.txt", "one")
	s.Step(start)
	writeFile(t, dir, "a.txt", "partially written")
	s.Step(start.Add(10 * time.Millisecond))
	writeFile(t, dir, "a.txt", "two")
	s.Step(start.Add(30 * time.Millisecond))
	s.Step(start.Add(129 * time.Millisecond))
	if got := readLog(t, dir); got != "app\n" {
		t.Fatalf("debounce rebuilt early: %q", got)
	}
	s.Step(start.Add(130 * time.Millisecond))
	s.Step(start.Add(time.Second))
	if got := readLog(t, dir); got != "app\napp\n" {
		t.Fatalf("expected one rebuild after the save, got %q; %v", got, &output)
	}
}

func TestWatchHandlesGlobAdditionsAndRemovals(t *testing.T) {
	dir := writeBuild(t, "default app\ntask app {\n inputs = [\"src/**/*.go\"]\n command = ["+helper("append", "log.txt", "app")+"]\n}\n")
	var output bytes.Buffer
	s := newWatchSession(watchOptions{file: filepath.Join(dir, "forge.build")}, io.Discard, &output)
	s.Step(time.Time{})
	writeFile(t, dir, "src/skip.txt", "non-matching")
	s.Step(time.Time{})
	if got := readLog(t, dir); got != "app\n" {
		t.Fatalf("nonmatching file triggered build: %q", got)
	}
	writeFile(t, dir, "src/deep/match.go", "matched")
	s.Step(time.Time{})
	if err := os.Remove(filepath.Join(dir, "src", "deep", "match.go")); err != nil {
		t.Fatal(err)
	}
	s.Step(time.Time{})
	if got := readLog(t, dir); got != "app\napp\napp\n" {
		t.Fatalf("expected rebuild after addition and removal, got %q; forge output %s", got, output.String())
	}
}

func TestWatchReportsRunnerErrorAndRecoversAfterInputEdit(t *testing.T) {
	dir := writeBuild(t, "default app\ntask app {\n inputs = [\"missing.txt\"]\n outputs = [\"copy.txt\"]\n command = ["+helper("copy", "missing.txt", "copy.txt")+"]\n}\n")
	var output bytes.Buffer
	s := newWatchSession(watchOptions{file: filepath.Join(dir, "forge.build")}, io.Discard, &output)
	s.Step(time.Time{})
	s.Step(time.Time{})
	if got := strings.Count(output.String(), "task \"app\" failed"); got != 1 {
		t.Fatalf("expected one runner error, got %d in %s", got, output.String())
	}
	writeFile(t, dir, "missing.txt", "repaired")
	s.Step(time.Time{})
	got, err := os.ReadFile(filepath.Join(dir, "copy.txt"))
	if err != nil || string(got) != "repaired" {
		t.Fatalf("repaired build did not run: %q (%v), %s", got, err, output.String())
	}
}

func TestWatchReloadsRepairedBuildFileAndItsChangedDefault(t *testing.T) {
	dir := writeBuild(t, "default app\ntask app { command = ["+helper("append", "log.txt", "app")+"] }\n")
	var output bytes.Buffer
	s := newWatchSession(watchOptions{file: filepath.Join(dir, "forge.build")}, io.Discard, &output)
	s.Step(time.Time{})
	writeFile(t, dir, "forge.build", "task app { invalidkey = 2 }")
	s.Step(time.Time{})
	s.Step(time.Time{})
	if got := strings.Count(output.String(), "forge watch: "); got != 1 {
		t.Fatalf("expected one invalid-file report, got %d in %q", got, output.String())
	}
	writeFile(t, dir, "forge.build", "default repaired\ntask repaired { command = ["+helper("append", "log.txt", "repaired")+"] }\n")
	s.Step(time.Time{})
	if got := readLog(t, dir); got != "app\nrepaired\n" {
		t.Fatalf("expected repaired default to be selected, got %q", got)
	}
}

func TestWatchUsesAlternateBuildRootAndExplicitTarget(t *testing.T) {
	dir := t.TempDir()
	src := "default app\ntask app { command = [" + helper("append", "log.txt", "wrong default") + "] }\n" +
		"task alt {\n inputs = [\"in.txt\"]\n command = [" + helper("append", "log.txt", "alternate") + "]\n}\n"
	writeFile(t, dir, "sub/alternate.build", src)
	writeFile(t, dir, "sub/in.txt", "one")
	var output bytes.Buffer
	s := newWatchSession(watchOptions{file: filepath.Join(dir, "sub", "alternate.build"), target: "alt"}, io.Discard, &output)
	s.Step(time.Time{})
	writeFile(t, dir, "in.txt", "outside the project")
	s.Step(time.Time{})
	writeFile(t, dir, "sub/in.txt", "two")
	s.Step(time.Time{})
	if got := readLog(t, filepath.Join(dir, "sub")); got != "alternate\nalternate\n" {
		t.Fatalf("explicit watch target logged %q; forge output %s", got, output.String())
	}
}

func TestGeneratedInputsDoNotCauseExtraWatchRuns(t *testing.T) {
	dir := writeBuild(t, "default app\n"+
		"task app {\n inputs = [\"gen/**/*.txt\"]\n outputs = [\"out.txt\"]\n command = ["+helper("copy", "gen/deep/a.txt", "out.txt")+"]\n}\n"+
		"task produce {\n inputs = [\"template.txt\"]\n outputs = [\"gen/deep/a.txt\"]\n command = ["+helper("copy", "template.txt", "gen/deep/a.txt")+"]\n}\n")
	var output bytes.Buffer
	s := newWatchSession(watchOptions{file: filepath.Join(dir, "forge.build"), jobs: 2}, io.Discard, &output)
	writeFile(t, dir, "template.txt", "first")
	s.Step(time.Time{})
	s.Step(time.Time{})
	writeFile(t, dir, "template.txt", "second")
	s.Step(time.Time{})
	s.Step(time.Time{})
	got, err := os.ReadFile(filepath.Join(dir, "out.txt"))
	if err != nil || string(got) != "second" || strings.Count(output.String(), "forge: app done") != 2 {
		t.Fatalf("output %q (%v), diagnostic %s", got, err, output.String())
	}
}

func TestWatchRetainsCLIOverrideAcrossBuildFileEdits(t *testing.T) {
	src := "default app\nsetting mode = file\ntask app {\n inputs = [\"in.txt\"]\n outputs = [\"mode.txt\"]\n env FORGE_TEST_MODE = setting mode\n command = [" + helper("envwrite", "FORGE_TEST_MODE", "mode.txt") + "]\n}\n"
	dir := writeBuild(t, src)
	writeFile(t, dir, "in.txt", "first")
	buildPath := filepath.Join(dir, "forge.build")
	opts, done, code := parseWatch([]string{"--set=mode=watch", "--debounce=0ms", "-f", buildPath}, io.Discard)
	if done || code != ExitOK {
		t.Fatalf("watch args exit %d", code)
	}
	var log bytes.Buffer
	s := newWatchSession(opts, io.Discard, &log)
	s.Step(time.Time{})
	writeFile(t, dir, "forge.build", strings.Replace(src, "= file", "= changed", 1))
	writeFile(t, dir, "in.txt", "second")
	s.Step(time.Time{})
	got, err := os.ReadFile(filepath.Join(dir, "mode.txt"))
	if err != nil || string(got) != "watch" || strings.Count(log.String(), "running app") != 2 {
		t.Fatalf("watch result %q, %v; log %q", got, err, &log)
	}
}
