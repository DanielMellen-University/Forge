package buildfile

import (
	"io/fs"
	"slices"
	"strings"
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

func TestExpandTerminalRecursiveStar(t *testing.T) {
	files := fstest.MapFS{
		"src/top":         {},
		"src/folder/deep": {},
		"outside":         {},
	}
	got := expand(t, files, "src/**")
	want := []string{"src/folder/deep", "src/top"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := expand(t, fstest.MapFS{"src": {}}, "src/**"); len(got) != 0 {
		t.Errorf("directory-qualified pattern matched a file with the directory's name: %v", got)
	}
}

func TestExpandOverlappingRecursivePaths(t *testing.T) {
	files := fstest.MapFS{
		"src/x.go":                {},
		"src/one/two/three/y.go":  {},
		"src/one/two/three/z.txt": {},
	}
	got := expand(t, files, "src/**/**/**/*.go", "src/**/*.go", "src/x.go")
	want := []string{"src/one/two/three/y.go", "src/x.go"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

type countedDirs struct {
	fstest.MapFS
	reads map[string]int
}

func (f countedDirs) ReadDir(dir string) ([]fs.DirEntry, error) {
	f.reads[dir]++
	return f.MapFS.ReadDir(dir)
}

func TestExpandSharesDirectoryListingsAcrossPatterns(t *testing.T) {
	f := countedDirs{
		MapFS: fstest.MapFS{"src/a.go": {}, "src/b.txt": {}, "outside/c.go": {}},
		reads: map[string]int{},
	}
	got, err := ExpandInputs(f, []Value{{Text: "src/**/*.go"}, {Text: "src/*.txt"}})
	want := []string{"src/a.go", "src/b.txt"}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("inputs %v, err %v, want %v", got, err, want)
	}
	if f.reads["."] != 1 || f.reads["src"] != 1 || len(f.reads) != 2 {
		t.Errorf("unexpected directory reads: %+v", f.reads)
	}
}

func TestExpandDoesNotTrackOwnStateFile(t *testing.T) {
	files := fstest.MapFS{
		".Forge/state.json":        {},
		"src/.forge/settings.json": {},
		"src/other.json":           {},
	}
	got := expand(t, files, "**/*.json")
	want := []string{"src/.forge/settings.json", "src/other.json"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if MatchInput("**/*.json", ".Forge/state.json") {
		t.Error("graph matching sees a state file excluded by expansion")
	}
}

func TestExpandSkipsSymlinksAndSpecialFiles(t *testing.T) {
	files := fstest.MapFS{
		"src/a.go":       {},
		"src/link.go":    {Mode: fs.ModeSymlink, Data: []byte("a.go")},
		"src/pipe.go":    {Mode: fs.ModeNamedPipe},
		"src/linked-dir": {Mode: fs.ModeSymlink, Data: []byte("../outside")},
		"outside/b.go":   {},
	}
	got := expand(t, files, "src/**/*.go")
	if !slices.Equal(got, []string{"src/a.go"}) {
		t.Errorf("got %v, want only regular source files", got)
	}
}

func TestExpandUnmatchedPatternsContributeNoInput(t *testing.T) {
	files := fstest.MapFS{"src/readme.txt": {}, "file-not-folder": {}}
	got := expand(t, files, "src/*.go", "missing/**/*.go", "file-not-folder/*.go", "explicit-missing.txt")
	if !slices.Equal(got, []string{"explicit-missing.txt"}) {
		t.Errorf("unmatched patterns became literal inputs: %v", got)
	}
}

type inaccessibleDir struct{ fstest.MapFS }

func (f inaccessibleDir) ReadDir(dir string) ([]fs.DirEntry, error) {
	if dir == "src" {
		return nil, fs.ErrPermission
	}
	return f.MapFS.ReadDir(dir)
}

func TestExpandReportsUnreadableDirectory(t *testing.T) {
	files := inaccessibleDir{fstest.MapFS{"src/main.go": {}}}
	_, err := ExpandInputs(files, []Value{{Text: "src/*.go", Pos: Pos{File: "forge.build", Line: 2, Col: 13}}})
	if err == nil || !strings.Contains(err.Error(), "forge.build:2:13: cannot expand input pattern \"src/*.go\": read \"src\": permission denied") {
		t.Fatalf("got %v, want a located directory error", err)
	}
}

func TestExpandedPathsAgreeWithGraphMatcher(t *testing.T) {
	files := fstest.MapFS{
		"file.go":             {},
		"src/direct.go":       {},
		"src/nested/sub.go":   {},
		"src/nested/test.txt": {},
		"other/other.go":      {},
		".forge/state.json":   {},
	}
	for _, pattern := range []string{"*.go", "**/*.go", "src/*/*.go", "src/**", "src/**/**/sub.go", "**/state.json", "./src//*.go"} {
		got := expand(t, files, pattern)
		var want []string
		for file := range files {
			if MatchInput(pattern, file) {
				want = append(want, file)
			}
		}
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%q: expansion %v, graph matcher %v", pattern, got, want)
		}
	}
}
