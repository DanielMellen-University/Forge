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

func TestResolveEnvironmentScopeAndPrecedence(t *testing.T) {
	const src = "setting mode = build\ntask a {\n env Z = setting mode default unused\n env A = setting noValue default fallback\n env B = literal\n}\ntask b { env A = setting mode }\ntask c {}\n"
	f, err := ParseValidated("forge.build", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		task string
		cli  map[string]string
		want []string
	}{
		{"a", nil, []string{"A=fallback", "B=literal", "Z=build"}},
		{"a", map[string]string{"mode": "", "noValue": "a=b"}, []string{"A=a=b", "B=literal", "Z="}},
		{"b", nil, []string{"A=build"}},
		{"c", nil, nil},
	} {
		settings, e := ResolveSettings(f, tt.cli)
		if e != nil {
			t.Fatal(e)
		}
		got, e := ResolveEnvironment(f.Task(tt.task), settings)
		if e != nil || !equal(got, tt.want) {
			t.Errorf("%s env = %v, %v; want %v", tt.task, got, e, tt.want)
		}
	}
	// Calling the resolver alone, without the file context, must not
	// turn a missing required setting into an implicit empty string.
	_, err = ResolveEnvironment(f.Task("b"), nil)
	if err == nil || !strings.Contains(err.Error(), "setting \"mode\" is not available") {
		t.Errorf("missing required value error = %v", err)
	}
}
