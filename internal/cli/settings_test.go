package cli

import (
	"bytes"
	"flag"
	"io"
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
