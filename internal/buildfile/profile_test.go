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
