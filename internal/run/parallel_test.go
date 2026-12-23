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
