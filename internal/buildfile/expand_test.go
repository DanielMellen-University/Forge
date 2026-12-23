package buildfile

import (
	"slices"
	"testing"
	"testing/fstest"
)

func expand(t *testing.T, files fstest.MapFS, inputs ...string) []string {
	t.Helper()
	values := make([]Value, len(inputs))
	for i, text := range inputs {
		values[i] = Value{Text: text, Pos: Pos{File: "forge.build", Line: i + 1, Col: 1}}
	}
	got, err := ExpandInputs(files, values)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestExpandLiteralInputs(t *testing.T) {
	got := expand(t, fstest.MapFS{}, "./src/z.go", "src//a.go", "src/z.go", "missing.txt")
	want := []string{"missing.txt", "src/a.go", "src/z.go"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestExpandSingleStarFiles(t *testing.T) {
	files := fstest.MapFS{
		"src/z.go":               {},
		"src/a.go":               {},
		"src/b.txt":              {},
		"src/y.GO":               {},
		"other.go":               {},
		"src/deep/x.go":          {},
		"src/directory.go/child": {},
	}
	if got, want := expand(t, files, "src/*.go", "./src/z.go"), []string{"src/a.go", "src/z.go"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestExpandRecursiveStarAtAnyDepth(t *testing.T) {
	files := fstest.MapFS{
		"src/z.go":         {},
		"src/one/a.txt":    {},
		"src/one/two/y.go": {},
		"src/other/a.go":   {},
		"outside/x.go":     {},
	}
	got := expand(t, files, "src/**/*.go")
	want := []string{"src/one/two/y.go", "src/other/a.go", "src/z.go"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
