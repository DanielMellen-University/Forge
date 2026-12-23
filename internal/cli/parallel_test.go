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
