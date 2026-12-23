package state

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProfileStateFilesDoNotReplaceOrdinaryOrOtherNamedState(t *testing.T) {
	dir := t.TempDir()
	for _, profile := range []string{"", "debug", "release"} {
		saved := New()
		saved.Tasks["app"] = TaskState{Commands: "key-" + profile}
		if err := saved.SaveProfile(dir, profile); err != nil {
			t.Fatal(err)
		}
	}
	for _, profile := range []string{"", "debug", "release"} {
		saved, warn := LoadProfile(dir, profile)
		if warn != "" || saved.Tasks["app"].Commands != "key-"+profile {
			t.Fatalf("%q: state=%+v warning=%q", profile, saved, warn)
		}
	}
	if err := New().SaveProfile(dir, "../escape"); err == nil {
		t.Fatal("invalid scope written")
	}
	if _, err := os.Stat(filepath.Join(dir, DirName, "profiles", "debug", FileName)); err != nil {
		t.Fatal(err)
	}
}
