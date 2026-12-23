package buildfile

import (
	"strings"
	"testing"
)

func TestResolveSettingsOverridesOnlyKnownNames(t *testing.T) {
	f, err := ParseValidated("forge.build", []byte("setting mode = build\nsetting spare = inert\ntask a { env A = setting optional default fallback }\n"))
	if err != nil {
		t.Fatal(err)
	}
	values, err := ResolveSettings(f, map[string]string{"mode": "", "optional": "cli"})
	if err != nil || values["mode"] != "" || values["optional"] != "cli" || values["spare"] != "inert" {
		t.Fatalf("settings = %v, %v", values, err)
	}
	_, err = ResolveSettings(f, map[string]string{"unknown": "sample-private"})
	if err == nil || !strings.Contains(err.Error(), "unknown setting \"unknown\"") || strings.Contains(err.Error(), "sample-private") {
		t.Fatalf("unknown override error = %v", err)
	}
}
