package buildfile

import "testing"

func TestCheckPath(t *testing.T) {
	valid := []string{"main.go", "src/main.go", "./src/main.go", "src//main.go", ".", "a..b/c"}
	for _, p := range valid {
		if why := checkPath(p); why != "" {
			t.Errorf("%q: unexpected error %q", p, why)
		}
	}
	invalid := []string{"", "/etc/passwd", "C:/tmp/x", "c:x", `src\main.go`, "../x", "src/../../x", "a\x00b"}
	for _, p := range invalid {
		if checkPath(p) == "" {
			t.Errorf("%q: expected an error", p)
		}
	}
}

func TestCleanPath(t *testing.T) {
	cases := map[string]string{
		"./src/main.go": "src/main.go",
		"src//main.go":  "src/main.go",
		"bin/":          "bin",
		".":             ".",
		"./":            ".",
		"a/./b":         "a/b",
	}
	for in, want := range cases {
		if got := CleanPath(in); got != want {
			t.Errorf("CleanPath(%q) = %q, want %q", in, got, want)
		}
	}
}
