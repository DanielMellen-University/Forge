package run

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
)

// buildReport builds target on p and returns the runner's report.
func buildReport(t *testing.T, p *project, target string) (*Report, error) {
	t.Helper()
	f, err := buildfile.Read(filepath.Join(p.dir, "forge.build"))
	if err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	r := &Runner{Dir: p.dir, Stdout: &out, Stderr: &errb, NoCache: !p.cache, Jobs: 1}
	if _, err := r.Build(f, target); err != nil {
		return r.LastReport(), err
	}
	rep := r.LastReport()
	if rep == nil {
		t.Fatal("LastReport is nil after a build")
	}
	return rep, nil
}

func wantEntry(t *testing.T, rep *Report, name string, status Status, reasonPart string) *TaskReport {
	t.Helper()
	e := rep.Find(name)
	if e == nil {
		t.Fatalf("report has no entry for %q: %+v", name, rep.Tasks)
	}
	if e.Status != status {
		t.Fatalf("%s status %q, want %q (entry %+v)", name, e.Status, status, *e)
	}
	if reasonPart != "" && !strings.Contains(e.Reason, reasonPart) {
		t.Fatalf("%s reason %q, want it to contain %q", name, e.Reason, reasonPart)
	}
	return e
}

func TestReportListsRanTasksWithReasons(t *testing.T) {
	p := chainProject(t)
	rep, err := buildReport(t, p, "app")
	if err != nil {
		t.Fatal(err)
	}
	if rep.Target != "app" || len(rep.Tasks) != 2 {
		t.Fatalf("report %+v", rep)
	}
	if rep.Tasks[0].Task != "gen" || rep.Tasks[1].Task != "app" {
		t.Fatalf("tasks not in dependency order: %+v", rep.Tasks)
	}
	wantEntry(t, rep, "gen", StatusRan, "no previous build recorded")
	wantEntry(t, rep, "app", StatusRan, "no previous build recorded")
	if rep.Summary.Ran != 2 || rep.Summary.Skipped != 0 {
		t.Fatalf("summary %+v", rep.Summary)
	}
	// A changed input names the input in the reason.
	p.write("version.txt", "2")
	rep, err = buildReport(t, p, "app")
	if err != nil {
		t.Fatal(err)
	}
	wantEntry(t, rep, "gen", StatusRan, "input changed: version.txt")
	wantEntry(t, rep, "app", StatusRan, "")
}

func TestReportListsSkippedTasks(t *testing.T) {
	p := chainProject(t)
	if _, err := buildReport(t, p, "app"); err != nil {
		t.Fatal(err)
	}
	rep, err := buildReport(t, p, "app")
	if err != nil {
		t.Fatal(err)
	}
	wantEntry(t, rep, "gen", StatusSkipped, "up to date")
	wantEntry(t, rep, "app", StatusSkipped, "up to date")
	if rep.Summary.Skipped != 2 || rep.Summary.Ran != 0 {
		t.Fatalf("summary %+v", rep.Summary)
	}
	text := rep.Text()
	for _, want := range []string{
		"build report for app:\n",
		"  gen: skipped (up to date)\n",
		"  app: skipped (up to date)\n",
		"summary: 0 ran, 0 restored, 2 skipped, 0 failed, 0 not-run\n",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("text report missing %q:\n%s", want, text)
		}
	}
}

func TestReportListsRestoredTasks(t *testing.T) {
	p := cacheProject(t)
	if _, err := buildReport(t, p, "app"); err != nil {
		t.Fatal(err)
	}
	p.remove("bin/app")
	p.remove("gen.txt")
	rep, err := buildReport(t, p, "app")
	if err != nil {
		t.Fatal(err)
	}
	wantEntry(t, rep, "gen", StatusRestored, "output missing: gen.txt")
	wantEntry(t, rep, "app", StatusRestored, "output missing: bin/app")
	if rep.Summary.Restored != 2 || rep.Summary.Ran != 0 {
		t.Fatalf("summary %+v", rep.Summary)
	}
	if text := rep.Text(); !strings.Contains(text, "gen: restored from cache (output missing: gen.txt)") {
		t.Fatalf("text report:\n%s", text)
	}
}

func TestReportListsFailedAndNotRunTasks(t *testing.T) {
	src := "default app\n" +
		"task app {\n  deps = [bad]\n  command = [" + helper("append", "log.txt", "app") + "]\n}\n" +
		"task bad {\n  command = [" + helper("fail") + "]\n}\n"
	p := newProject(t, src)
	rep, err := buildReport(t, p, "app")
	if err == nil {
		t.Fatal("expected the build to fail")
	}
	e := wantEntry(t, rep, "bad", StatusFailed, "no previous build recorded")
	if e.ExitStatus == nil || *e.ExitStatus != 3 {
		t.Fatalf("exit status %+v, want 3", e.ExitStatus)
	}
	if len(e.Command) != 2 || e.Command[1] != "fail" {
		t.Fatalf("command %v, want the failing helper command", e.Command)
	}
	if !strings.Contains(e.Error, "exit status 3") {
		t.Fatalf("error %q", e.Error)
	}
	wantEntry(t, rep, "app", StatusNotRun, "dependency failed: bad")
	if rep.Summary.Failed != 1 || rep.Summary.NotRun != 1 {
		t.Fatalf("summary %+v", rep.Summary)
	}
	text := rep.Text()
	if !strings.Contains(text, "bad: failed (exit status 3): ") ||
		!strings.Contains(text, "app: not-run (dependency failed: bad)") {
		t.Fatalf("text report:\n%s", text)
	}
}

func TestReportJSONShape(t *testing.T) {
	p := chainProject(t)
	rep, err := buildReport(t, p, "app")
	if err != nil {
		t.Fatal(err)
	}
	data, err := rep.JSON()
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Target string `json:"target"`
		Tasks  []struct {
			Task       string `json:"task"`
			Status     string `json:"status"`
			Reason     string `json:"reason"`
			DurationMs int64  `json:"durationMs"`
		} `json:"tasks"`
		Summary struct {
			Ran     int `json:"ran"`
			Skipped int `json:"skipped"`
		} `json:"summary"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("decode %s: %v", data, err)
	}
	if decoded.Target != "app" || len(decoded.Tasks) != 2 ||
		decoded.Tasks[0].Task != "gen" || decoded.Tasks[0].Status != "ran" ||
		decoded.Tasks[0].Reason == "" || decoded.Summary.Ran != 2 {
		t.Fatalf("decoded %+v from %s", decoded, data)
	}
}
