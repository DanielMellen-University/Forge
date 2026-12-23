package releaseprep

import (
	"testing"

	"github.com/DanielMellen-University/Forge/internal/version"
)

func TestTargetNamesArePortableAndSpecific(t *testing.T) {
	for _, tc := range []struct {
		target       Target
		name, suffix string
	}{
		{Target{"linux", "amd64"}, "forge", "_linux_amd64.zip"},
		{Target{"windows", "amd64"}, "forge.exe", "_windows_amd64.zip"},
	} {
		name, nameErr := tc.target.BinaryName()
		zip, zipErr := tc.target.ArchiveName()
		if nameErr != nil || zipErr != nil || name != tc.name || zip != "forge_"+version.Current+tc.suffix {
			t.Fatalf("target %+v: binary %q (%v), archive %q (%v)", tc.target, name, nameErr, zip, zipErr)
		}
	}
	for _, target := range []Target{{"linux", "arm64"}, {"../unsafe", "amd64"}, {"windows", ""}} {
		if _, err := target.ArchiveName(); err == nil {
			t.Errorf("accepted unsupported target %+v", target)
		}
	}
}
