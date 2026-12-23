package buildfile

import "testing"

func TestMatchSegment(t *testing.T) {
	for _, tc := range []struct {
		pattern, name string
		want          bool
	}{
		{"*.go", "main.go", true},
		{"*.go", ".go", true},
		{"*.go", "main.GO", false},
		{"a*a", "a", false},
		{"a*a", "aa", true},
		{"a*b*c", "abbbc", true},
		{"a*b*c", "aac", false},
		{"x[y]?*", "x[y]?.txt", true},
		{"x[y]?*", "xyZ.txt", false},
		{"main.go", "main.go", true},
		{"main.go", "other.go", false},
		{"*.go", "résumé.go", true},
	} {
		if got := matchSegment(tc.pattern, tc.name); got != tc.want {
			t.Errorf("matchSegment(%q, %q) = %t, want %t", tc.pattern, tc.name, got, tc.want)
		}
	}
}

func TestMatchInputSingleLevel(t *testing.T) {
	for _, tc := range []struct {
		input, file string
		want        bool
	}{
		{"./src//*.go", "src/main.go", true},
		{"src/*.go", "src/nested/main.go", false},
		{"src/*.go", "src/main.txt", false},
		{"s*/main.go", "src/main.go", true},
		{"src/main.go", "./src/main.go", true},
		{"src/main.go", "src/MAIN.go", false},
	} {
		if got := MatchInput(tc.input, tc.file); got != tc.want {
			t.Errorf("MatchInput(%q, %q) = %t, want %t", tc.input, tc.file, got, tc.want)
		}
	}
}

func TestMatchInputRecursive(t *testing.T) {
	for _, tc := range []struct {
		input, file string
		want        bool
	}{
		{"src/**/*.go", "src/main.go", true},
		{"src/**/*.go", "src/nested/deep/main.go", true},
		{"src/**/*.go", "other/nested/main.go", false},
		{"src/**/*.go", "src/nested/deep/main.txt", false},
		{"**/test/**/a.go", "test/a.go", true},
		{"**/test/**/a.go", "src/test/one/two/a.go", true},
		{"**/test/**/a.go", "src/test/one/b.go", false},
		{"src/**", "src/a/b.txt", true},
		{"src/**", "src", false},
		{"**", "one.txt", true},
	} {
		if got := MatchInput(tc.input, tc.file); got != tc.want {
			t.Errorf("MatchInput(%q, %q) = %t, want %t", tc.input, tc.file, got, tc.want)
		}
	}
}
