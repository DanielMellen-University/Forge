package cache

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const repairFixture = ".forge-cache-repair-fixture"

func childStore(t *testing.T, ctx context.Context, dir, mode string) *exec.Cmd {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return exec.CommandContext(ctx, exe, "-test.run=^TestCacheRepairSubprocess$", "--", repairFixture, dir, mode)
}

func TestCacheRepairSubprocess(t *testing.T) {
	if len(os.Args) < 4 || os.Args[len(os.Args)-3] != repairFixture {
		return
	}
	dir, mode := os.Args[len(os.Args)-2], os.Args[len(os.Args)-1]
	if data, err := os.ReadFile(filepath.Join(dir, repairFixture)); err != nil || string(data) != repairFixture {
		t.Fatal("not a marked synthetic cache fixture")
	}
	if mode == "lock" {
		if _, err := lockEntry(dir, "shared"); err != nil {
			t.Fatal(err)
		}
		fmt.Println("CACHE_LOCKED")
		// Intentionally skip the unlock to exercise process-owned locks.
		os.Exit(0)
	}
	if mode != "store" {
		t.Fatal("unexpected cache fixture subprocess mode")
	}
	if _, err := io.ReadFull(os.Stdin, make([]byte, 1)); err != nil {
		t.Fatal(err)
	}
	stored, err := Store(dir, "shared", "app", []string{"out"})
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("CACHE_STORED=%t\n", stored)
}

func TestConcurrentBuildProcessesRepairOneEntry(t *testing.T) {
	if !entryLocksSupported {
		t.Skip("cross-process repair lock unavailable")
	}
	dir := t.TempDir()
	write(t, dir, repairFixture, repairFixture)
	write(t, dir, "out", "original")
	if stored, err := Store(dir, "shared", "app", []string{"out"}); !stored || err != nil {
		t.Fatalf("initial store: stored %v, err %v", stored, err)
	}
	write(t, entryDir(dir, "shared"), "0", "damaged")
	write(t, dir, "out", "rebuilt")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	start := make(chan struct{})
	type result struct {
		out string
		err error
	}
	finished := make(chan result, 8)
	for range cap(finished) {
		cmd := childStore(t, ctx, dir, "store")
		cmd.Stdin = strings.NewReader("x")
		go func() {
			<-start
			out, err := cmd.CombinedOutput()
			finished <- result{string(out), err}
		}()
	}
	close(start)
	winners := 0
	for range cap(finished) {
		res := <-finished
		if res.err != nil {
			t.Errorf("store subprocess: %v\n%s", res.err, res.out)
			continue
		}
		if strings.Contains(res.out, "CACHE_STORED=true") {
			winners++
		} else if !strings.Contains(res.out, "CACHE_STORED=false") {
			t.Errorf("missing store result: %q", res.out)
		}
	}
	if winners != 1 {
		t.Fatalf("repair winners = %d, want one", winners)
	}
	if err := os.Remove(filepath.Join(dir, "out")); err != nil {
		t.Fatal(err)
	}
	if restored, err := Restore(dir, "shared", []string{"out"}); !restored || err != nil {
		t.Fatalf("restore after concurrent repair: restored %v, err %v", restored, err)
	}
	if read(t, dir, "out") != "rebuilt" {
		t.Fatal("repaired entry contains the wrong output")
	}
}

func TestCacheLockDoesNotSurviveProcessExit(t *testing.T) {
	if !entryLocksSupported {
		t.Skip("cross-process repair lock unavailable")
	}
	dir := t.TempDir()
	write(t, dir, repairFixture, repairFixture)
	write(t, dir, "out", "next process")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := childStore(t, ctx, dir, "lock").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "CACHE_LOCKED") {
		t.Fatalf("abandon lock: %v\n%s", err, out)
	}
	// The named lock remains on disk, but it cannot prevent publication.
	locks, err := os.ReadDir(filepath.Join(dir, ".forge", lockDirName))
	if err != nil || len(locks) != 1 {
		t.Fatalf("lock file did not remain: %v, err %v", locks, err)
	}
	child := childStore(t, ctx, dir, "store")
	child.Stdin = strings.NewReader("x")
	out, err = child.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "CACHE_STORED=true") {
		t.Fatalf("publish after process exit: %v\n%s", err, out)
	}
}
