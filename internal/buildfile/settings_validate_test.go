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
