package cli

import (
	"strings"
	"testing"
)

func TestBuildJobsFlag(t *testing.T) {
	src := "default all\n" +
		"task all { deps = [waiter, maker] }\n" +
		"task waiter {\n  command = [" + helper("waitfor", "made.txt") + "]\n}\n" +
		"task maker {\n  command = [" + helper("touch", "made.txt") + "]\n}\n"
	dir := writeBuild(t, src)
	code, _, errb := run(t, dir, "build", "-j", "2")
	if code != ExitOK {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
}

func TestBuildJobsFlagForms(t *testing.T) {
	src := "task a {\n  command = [" + helper("append", "log.txt", "a") + "]\n}\n"
	for _, args := range [][]string{
		{"build", "--jobs=1", "a"},
		{"build", "a", "-j=1"},
		{"build", "-j", "0", "a"},
	} {
		dir := writeBuild(t, src)
		code, _, errb := run(t, dir, args...)
		if code != ExitOK || !strings.Contains(errb, "forge: a done") {
			t.Fatalf("%v: code %d, stderr %q", args, code, errb)
		}
	}
}

func TestBuildJobsNegative(t *testing.T) {
	dir := writeBuild(t, "task a {}\n")
	code, _, errb := run(t, dir, "build", "-j", "-1", "a")
	if code != ExitUsage || !strings.Contains(errb, "-j must be 0 or more") {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
	code, _, errb = run(t, dir, "build", "-j", "many", "a")
	if code != ExitUsage || !strings.Contains(errb, "many") {
		t.Fatalf("code %d, stderr %q", code, errb)
	}
}
