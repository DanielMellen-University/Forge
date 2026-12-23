package run

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
)

// buildJobs builds target with an explicit concurrency limit.
func (p *project) buildJobs(target string, jobs int) ([]string, string, error) {
	p.t.Helper()
	f, err := buildfile.Read(filepath.Join(p.dir, "forge.build"))
	if err != nil {
		p.t.Fatal(err)
	}
	var out, errb bytes.Buffer
	r := &Runner{Dir: p.dir, Stdout: &out, Stderr: &errb, Jobs: jobs}
	ran, err := r.Build(f, target)
	return ran, errb.String(), err
}

// The waiter task is declared first and blocks until the maker task
// creates a file, so the build can only finish if they overlap.
func TestParallelIndependentTasksOverlap(t *testing.T) {
	src := "default all\n" +
		"task all { deps = [waiter, maker] }\n" +
		"task waiter {\n  command = [" + helper("waitfor", "made.txt") + "]\n}\n" +
		"task maker {\n  command = [" + helper("touch", "made.txt") + "]\n}\n"
	p := newProject(t, src)
	ran, log, err := p.buildJobs("all", 2)
	if err != nil {
		t.Fatalf("build: %v\n%s", err, log)
	}
	if strings.Join(ran, ",") != "waiter,maker,all" {
		t.Fatalf("ran %v", ran)
	}
}

func TestJobsOneRunsInOrder(t *testing.T) {
	src := "default all\n" +
		"task all { deps = [b, a] }\n" +
		"task a {\n  command = [" + helper("append", "log.txt", "a") + "]\n}\n" +
		"task b {\n  command = [" + helper("append", "log.txt", "b") + "]\n}\n"
	p := newProject(t, src)
	if _, _, err := p.buildJobs("all", 1); err != nil {
		t.Fatal(err)
	}
	// Declaration order wins among ready tasks, not deps order.
	if got := p.read("log.txt"); got != "a\nb\n" {
		t.Fatalf("log %q", got)
	}
}

func TestParallelFailureStopsDependents(t *testing.T) {
	src := "default all\n" +
		"task all { deps = [after] }\n" +
		"task after {\n  deps = [bad]\n  command = [" + helper("append", "log.txt", "after") + "]\n}\n" +
		"task bad {\n  command = [" + helper("fail") + "]\n}\n" +
		"task side {\n  command = [" + helper("sleep", "50") + "]\n}\n"
	p := newProject(t, src)
	// side is not needed by all, so only bad and its dependents run.
	_, _, err := p.buildJobs("all", 4)
	if err == nil || !strings.Contains(err.Error(), "task \"bad\" failed") {
		t.Fatalf("err %v", err)
	}
	if _, err := os.Stat(filepath.Join(p.dir, "log.txt")); err == nil {
		t.Fatal("dependent ran after a failure")
	}
}

func TestParallelSkipsUpToDate(t *testing.T) {
	var src strings.Builder
	src.WriteString("default all\ntask all { deps = [a, b, c] }\n")
	for _, name := range []string{"a", "b", "c"} {
		src.WriteString("task " + name + " {\n  outputs = [\"" + name + ".txt\"]\n  command = [" +
			helper("copy", "in.txt", name+".txt") + "]\n}\n")
	}
	p := newProject(t, src.String())
	p.write("in.txt", "x")
	ran, _, err := p.buildJobs("all", 3)
	if err != nil || len(ran) != 4 {
		t.Fatalf("first build ran %v, err %v", ran, err)
	}
	ran, log, err := p.buildJobs("all", 3)
	if err != nil || len(ran) != 0 {
		t.Fatalf("second build ran %v, err %v\n%s", ran, err, log)
	}
	for _, name := range []string{"a", "b", "c", "all"} {
		if !strings.Contains(log, "forge: "+name+" is up to date") {
			t.Fatalf("log missing skip for %s:\n%s", name, log)
		}
	}
}

func TestEffectiveJobs(t *testing.T) {
	if got := (&Runner{Jobs: 3}).effectiveJobs(); got != 3 {
		t.Fatalf("jobs 3 gave %d", got)
	}
	if got := (&Runner{Jobs: 1}).effectiveJobs(); got != 1 {
		t.Fatalf("jobs 1 gave %d", got)
	}
	for _, jobs := range []int{0, -2} {
		got := (&Runner{Jobs: jobs}).effectiveJobs()
		if got < 1 || got > maxAutoJobs {
			t.Fatalf("jobs %d gave %d, want 1..%d", jobs, got, maxAutoJobs)
		}
	}
}

func TestSyncWriterSerializes(t *testing.T) {
	var buf bytes.Buffer
	w := &syncWriter{mu: &sync.Mutex{}, w: &buf}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				w.Write([]byte("line\n"))
			}
		}()
	}
	wg.Wait()
	if got := strings.Count(buf.String(), "line\n"); got != 1000 {
		t.Fatalf("wrote %d whole lines, want 1000", got)
	}
}

func TestDependentWaitsForAllDependencies(t *testing.T) {
	src := "default app\n" +
		"task app {\n  deps = [left, right]\n  inputs = [\"left.txt\", \"right.txt\"]\n  outputs = [\"app.txt\"]\n  command = [" + helper("copy", "left.txt", "app.txt") + "]\n}\n" +
		"task left {\n  outputs = [\"left.txt\"]\n  command = [" + helper("sleep", "100") + "]\n  command = [" + helper("touch", "left.txt") + "]\n}\n" +
		"task right {\n  outputs = [\"right.txt\"]\n  command = [" + helper("touch", "right.txt") + "]\n}\n"
	p := newProject(t, src)
	ran, _, err := p.buildJobs("app", 4)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(ran, ",") != "left,right,app" {
		t.Fatalf("ran %v", ran)
	}
}
