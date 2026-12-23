package run

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
	"github.com/DanielMellen-University/Forge/internal/state"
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

func TestBuildUsesResolvedSettingsAcrossIndependentTasks(t *testing.T) {
	const key = "FORGE_TEST_MODE"
	t.Setenv(key, "parent")
	dir := t.TempDir()
	src := "setting mode = project\ntask first {\n env " + key + " = setting mode\n command = [" + helper("envwrite", key, "first.txt") + "]\n}\n" +
		"task other { command = [" + helper("envwrite", key, "other.txt") + "] }\n" +
		"task all { deps = [first, other] }\n"
	f, err := buildfile.ParseValidated("forge.build", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	r := &Runner{Dir: dir, Jobs: 2, Settings: map[string]string{"mode": "cli"}}
	if _, err := r.Build(f, "all"); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{"first.txt": "cli", "other.txt": "parent"} {
		data, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil || string(data) != want {
			t.Fatalf("%s = %q, %v; want %q", file, data, err, want)
		}
	}
}

func TestBuildRejectsUnknownOverrideBeforeStartingTasks(t *testing.T) {
	dir := t.TempDir()
	f := &buildfile.File{Tasks: []*buildfile.Task{task(t, "command = ["+helper("touch", "did-run")+"]")}}
	r := &Runner{Dir: dir, Settings: map[string]string{"typo": "bad"}}
	if _, err := r.Build(f, "t"); err == nil || !strings.Contains(err.Error(), "unknown setting \"typo\"") {
		t.Fatalf("build error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "did-run")); !os.IsNotExist(err) {
		t.Fatalf("command executed with invalid override: %v", err)
	}
}

func TestSettingsSeparateIncrementalAndCacheEntries(t *testing.T) {
	const key = "FORGE_TEST_COLOR"
	dir := t.TempDir()
	f, err := buildfile.ParseValidated("forge.build", []byte("setting color = blue\ntask t {\n outputs = [\"color.txt\"]\n env "+key+" = setting color\n command = ["+helper("envwrite", key, "color.txt")+"]\n}\n"))
	if err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	r := &Runner{Dir: dir, Stderr: &log}
	for _, step := range []struct {
		override, want, status string
		remove                 bool
	}{
		{"", "blue", "running t", false},
		{"", "blue", "up to date", false},
		{"green", "green", "running t", false},
		{"green", "green", "restored from cache", true},
		{"", "blue", "restored from cache", false},
	} {
		if step.remove {
			if err := os.Remove(filepath.Join(dir, "color.txt")); err != nil {
				t.Fatal(err)
			}
		}
		log.Reset()
		r.Settings = nil
		if step.override != "" {
			r.Settings = map[string]string{"color": step.override}
		}
		if _, err := r.Build(f, "t"); err != nil {
			t.Fatal(err)
		}
		if step.override == "green" && !step.remove {
			report := r.LastReport()
			if len(report.Tasks) != 1 || report.Tasks[0].Reason != state.ReasonCommand ||
				!strings.Contains(report.Tasks[0].Reason, "environment") {
				t.Fatalf("environment-only rebuild report = %+v", report.Tasks)
			}
		}
		got, err := os.ReadFile(filepath.Join(dir, "color.txt"))
		if err != nil || string(got) != step.want || !strings.Contains(log.String(), step.status) {
			t.Fatalf("override %q: output %q, %v; log %q; want %q and %q", step.override, got, err, &log, step.want, step.status)
		}
	}
}

func TestOnlyEffectiveTaskBindingsInfluenceItsExecutionKey(t *testing.T) {
	const key = "FORGE_TEST_LABEL"
	dir := t.TempDir()
	var log bytes.Buffer
	r := &Runner{Dir: dir, Stderr: &log, Settings: map[string]string{"used": "synthetic-override-value"}}
	for i, setting := range []string{"one", "two"} {
		src := "setting used = " + setting + "\nsetting unused = " + setting + "\ntask t {\n outputs = [\"out.txt\"]\n env " + key + " = setting used default " + setting + "\n command = [" + helper("envwrite", key, "out.txt") + "]\n}\n"
		f, err := buildfile.ParseValidated("forge.build", []byte(src))
		if err != nil {
			t.Fatal(err)
		}
		log.Reset()
		ran, err := r.Build(f, "t")
		if err != nil || (i == 0 && len(ran) != 1) || (i == 1 && (len(ran) != 0 || !strings.Contains(log.String(), "up to date"))) {
			t.Fatalf("iteration %d ran %v, error %v, log %q", i, ran, err, &log)
		}
	}
	root := filepath.Join(dir, ".forge")
	checked := map[string]int{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || (d.Name() != "state.json" && d.Name() != "manifest.json") {
			return nil
		}
		checked[d.Name()]++
		content, err := os.ReadFile(path)
		if strings.Contains(string(content), "synthetic-override-value") {
			t.Errorf("raw assignment value in %s", path)
		}
		return err
	})
	if err != nil || checked["state.json"] != 1 || checked["manifest.json"] != 1 {
		t.Fatalf("checked metadata %v, error %v", checked, err)
	}
}
