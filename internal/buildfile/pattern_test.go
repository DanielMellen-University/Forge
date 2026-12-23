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
