package version

import "testing"

func TestPreparedSourceVersion(t *testing.T) {
	if Current != "1.0.0" {
		t.Fatalf("version = %q; want 1.0.0", Current)
	}
}
