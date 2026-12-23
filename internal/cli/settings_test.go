package cli

import (
	"bytes"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSettingFlagSupportsRepeatedAndAttachedOverrides(t *testing.T) {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	settings := settingsFlag(fs)
	rest, done, code := parseFlagsAnywhere(fs, []string{"--set", "mode=first", "app", "--set=mode=a=b c", "--set", "empty=", "--", "--set"}, io.Discard)
	if done || code != ExitOK || len(rest) != 2 || rest[0] != "app" || rest[1] != "--set" ||
		len(*settings) != 2 || (*settings)["mode"] != "a=b c" || (*settings)["empty"] != "" {
		t.Fatalf("parsed rest %v, done %v, code %d and overrides %v", rest, done, code, *settings)
	}
}

func TestMalformedSettingFlagDoesNotEchoInput(t *testing.T) {
	for _, args := range [][]string{
		{"--set", "sensitive-placeholder"},
		{"--set=9name=sensitive-placeholder"},
		{"---set=mode=sensitive-placeholder"},
		{"--set", "ok=sensitive-placeholder\x00"},
		{"--set"},
	} {
		fs := flag.NewFlagSet("build", flag.ContinueOnError)
		settingsFlag(fs)
		var stderr bytes.Buffer
		_, done, code := parseFlagsAnywhere(fs, args, &stderr)
		if !done || code != ExitUsage || !strings.Contains(stderr.String(), "--set:") || strings.Contains(stderr.String(), "sensitive-placeholder") {
			t.Fatalf("invalid --set: exit %d, stderr %q", code, &stderr)
		}
	}
}

func TestBuildCLIInjectsOverrideAfterTaskName(t *testing.T) {
	dir := writeBuild(t, "setting mode = file\ntask app {\n env FORGE_TEST_MODE = setting mode default fallback\n command = ["+helper("envwrite", "FORGE_TEST_MODE", "mode.txt")+"]\n}\n")
	code, out, stderr := run(t, dir, "build", "app", "--set", "mode=sample CLI value")
	if code != ExitOK || strings.Contains(out+stderr, "sample CLI value") {
		t.Fatalf("exit %d, output %q, stderr %q", code, out, stderr)
	}
	got, err := os.ReadFile(filepath.Join(dir, "mode.txt"))
	if err != nil || string(got) != "sample CLI value" {
		t.Fatalf("mode.txt = %q, %v", got, err)
	}
}

func TestBuildCLICachesEmptyOverrideAsItsOwnValue(t *testing.T) {
	t.Setenv("FORGE_TEST_COLOR", "ambient")
	dir := writeBuild(t, "default app\nsetting color = blue\ntask app {\n outputs = [\"color.txt\"]\n env FORGE_TEST_COLOR = setting color\n command = ["+helper("envwrite", "FORGE_TEST_COLOR", "color.txt")+"]\n}\n")
	output := filepath.Join(dir, "color.txt")
	for _, step := range []struct {
		args          []string
		value, status string
		remove        bool
	}{
		{[]string{"build"}, "blue", "running app", false},
		{[]string{"build", "--set=color="}, "", "running app", false},
		{[]string{"build", "--set", "color="}, "", "restored from cache", true},
		{[]string{"build"}, "blue", "restored from cache", true},
	} {
		if step.remove {
			if err := os.Remove(output); err != nil {
				t.Fatal(err)
			}
		}
		code, _, stderr := run(t, dir, step.args...)
		got, err := os.ReadFile(output)
		if code != ExitOK || err != nil || string(got) != step.value || !strings.Contains(stderr, step.status) {
			t.Fatalf("%v: exit %d, output %q (%v), diagnostic %q", step.args, code, got, err, stderr)
		}
	}
}
