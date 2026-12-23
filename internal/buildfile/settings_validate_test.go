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

func TestEnvironmentReferenceRequiresDeclarationOrDefault(t *testing.T) {
	const good = "task a {\n env A = setting later\n env B = setting fallback default \"\"\n}\nsetting later = build\n"
	if _, err := ParseValidated("forge.build", []byte(good)); err != nil {
		t.Fatal(err)
	}
	const bad = "task a {\n env A = setting missed\n env B = setting été default fine\n}\n"
	_, err := ParseValidated("forge.build", []byte(bad))
	if err == nil || !strings.Contains(err.Error(), "forge.build:2:18: setting \"missed\" is not declared and has no default") ||
		!strings.Contains(err.Error(), "forge.build:3:18: invalid setting name") {
		t.Fatalf("error = %v", err)
	}
}

func TestRejectNULWithoutEchoingValues(t *testing.T) {
	src := "setting one = \"example-private\x00\"\ntask a {\n env A = \"example-private\x00\"\n env B = setting two default \"example-private\x00\"\n}\n"
	_, err := ParseValidated("forge.build", []byte(src))
	if err == nil || strings.Count(err.Error(), "contains a NUL byte") != 3 || strings.Contains(err.Error(), "example-private") {
		t.Fatalf("expected three redacted NUL validation errors, got %v", err)
	}
}
