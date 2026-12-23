package buildfile

import (
	"strings"
	"testing"
)

func TestParseProfileDefaultSelections(t *testing.T) {
	file, err := Parse("profile.build", []byte(`
profile debug { default dev }
profile release {
    # profile can select different commands via its root task
    default package
}
task dev {}
task package {}
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(file.Profiles) != 2 || file.Profiles[0].Name.Text != "debug" ||
		file.Profiles[0].Default.Text != "dev" || file.Profiles[1].Default.Text != "package" {
		t.Fatalf("profiles not parsed: %+v", file.Profiles)
	}
}

func TestProfileDuplicateDefaultIsLocated(t *testing.T) {
	_, err := Parse("profile.build", []byte("profile debug {\n default one\n default two\n}\n"))
	if err == nil || !strings.Contains(err.Error(), "profile.build:3:2: profile default is set more than once") {
		t.Fatalf("parse error = %v", err)
	}
}

func TestParseProfileSettingsAndEnvironment(t *testing.T) {
	file, err := Parse("profile.build", []byte(`profile debug {
    setting mode = "debug value"
    env MODE = setting mode default fallback
    env EMPTY = ""
    default app
}
profile release { setting mode = release }
`))
	if err != nil {
		t.Fatal(err)
	}
	p := file.Profiles[0]
	if len(p.Settings) != 1 || p.Settings[0].Name.Text != "mode" || p.Settings[0].Value.Text != "debug value" ||
		len(p.Env) != 2 || p.Env[0].Setting.Text != "mode" || p.Env[0].Value.Text != "fallback" ||
		p.Env[1].Setting != nil || p.Env[1].Value.Text != "" || file.Profiles[1].Settings[0].Value.Text != "release" {
		t.Fatalf("profile configuration was not preserved: %+v", p)
	}
}
