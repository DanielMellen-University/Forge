package buildfile

import (
	"strings"
	"testing"
)

func TestCRLFAndByteOrderMark(t *testing.T) {
	src := "\ufeff" + strings.ReplaceAll(sample, "\n", "\r\n")
	f, err := Parse("t.build", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Tasks) != 2 || f.Default == nil || f.Default.Text != "app" {
		t.Fatalf("unexpected parse result: %+v", f)
	}
}

func TestCRLFErrorLocation(t *testing.T) {
	_, err := Parse("t.build", []byte("task app {\r\n  comand = [\"x\"]\r\n}\r\n"))
	if err == nil || err.Error() != "t.build:2:3: unknown task key \"comand\"" {
		t.Fatalf("got %v", err)
	}
}
