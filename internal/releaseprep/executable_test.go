package releaseprep

import (
	"strings"
	"testing"
)

func TestVerifyExecutableRejectsIncorrectPackageInputs(t *testing.T) {
	for _, tc := range []struct {
		target Target
		want   string
	}{
		{Target{"linux", "amd64"}, "Linux amd64 ELF"},
		{Target{"windows", "amd64"}, "Windows amd64 PE"},
	} {
		for _, binary := range [][]byte{nil, []byte("a text file"), []byte("MZ"), []byte{0x7f, 'E', 'L', 'F'}} {
			if err := VerifyExecutable(tc.target, binary); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("%+v %q: %v", tc.target, binary, err)
			}
		}
	}
}
