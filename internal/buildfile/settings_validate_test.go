package buildfile

import (
	"strings"
	"testing"
)

func TestPortableSettingNames(t *testing.T) {
	for _, n := range []string{"MODE", "render.profile", "feature-2", "_leading"} {
		if !ValidSettingName(n) {
			t.Errorf("rejected name %q", n)
		}
	}
	for _, n := range []string{"", "9a", "-top", "é", "a=b", "a b", "a\nb"} {
		if ValidSettingName(n) {
			t.Errorf("accepted invalid name %q", n)
		}
	}
	_, err := ParseValidated("forge.build", []byte("setting mode = release\nsetting défaut = debug\n"))
	if err == nil || !strings.Contains(err.Error(), "forge.build:2:9: invalid setting name") {
		t.Fatalf("error = %v", err)
	}
}

func TestDuplicateSettingReportsBothLocations(t *testing.T) {
	_, err := ParseValidated("forge.build", []byte("setting mode = debug\nsetting MODE = release\nsetting mode = test\n"))
	want := "forge.build:3:9: setting \"mode\" is defined more than once (first at line 1)"
	if err == nil || err.Error() != want {
		t.Fatalf("error = %v, want %s", err, want)
	}
}

func TestEnvironmentNamesArePortableAndTaskLocal(t *testing.T) {
	const src = "task a {\n env A.B = literal\n env MODE = release\n env mode = debug\n}\ntask b { env mode = test }\n"
	_, err := ParseValidated("forge.build", []byte(src))
	if err == nil {
		t.Fatal("accepted invalid and duplicate names")
	}
	lines := strings.Split(err.Error(), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], "forge.build:2:6: invalid environment variable name") ||
		!strings.Contains(lines[1], "forge.build:4:6: environment variable \"mode\" is set more than once in task \"a\"") {
		t.Fatalf("error = %v", err)
	}
}
