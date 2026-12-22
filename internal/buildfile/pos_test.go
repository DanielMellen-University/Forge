package buildfile

import "testing"

func TestErrorFormat(t *testing.T) {
	err := errorf(Pos{File: "forge.build", Line: 3, Col: 7}, "unknown key %q", "comand")
	want := `forge.build:3:7: unknown key "comand"`
	if err.Error() != want {
		t.Fatalf("got %q, want %q", err.Error(), want)
	}
}
