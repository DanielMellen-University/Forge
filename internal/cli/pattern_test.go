package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func patternProject(t *testing.T, input string) string {
	t.Helper()
	return writeBuild(t, "default app\n"+
		"task app {\n  inputs = [\""+input+"\"]\n"+
		"  outputs = [\"out.txt\"]\n  command = ["+helper("append", "out.txt", "run")+"]\n}\n")
}

func wantPatternBuild(t *testing.T, dir string, rebuild bool, args ...string) {
	t.Helper()
	code, _, errb := run(t, dir, append([]string{"build"}, args...)...)
	want := "forge: app is up to date"
	if rebuild {
		want = "forge: running app"
	}
	if code != ExitOK || !strings.Contains(errb, want) {
		t.Fatalf("code %d, stderr %q, want %q", code, errb, want)
	}
}

func TestSingleStarRebuildsAfterMatchedFileEdit(t *testing.T) {
	dir := patternProject(t, "src/*.go")
	writeFile(t, dir, "src/main.go", "one")
	wantPatternBuild(t, dir, true)
	wantPatternBuild(t, dir, false)
	writeFile(t, dir, "src/main.go", "two")
	wantPatternBuild(t, dir, true)
	wantPatternBuild(t, dir, false)
}

func TestRecursiveGlobRebuildsOnAddedAndRemovedFiles(t *testing.T) {
	dir := patternProject(t, "src/**/*.go")
	writeFile(t, dir, "src/main.go", "one")
	wantPatternBuild(t, dir, true)
	wantPatternBuild(t, dir, false)
	writeFile(t, dir, "src/nested/deep/added.go", "two")
	wantPatternBuild(t, dir, true)
	wantPatternBuild(t, dir, false)
	if err := os.Remove(filepath.Join(dir, "src", "nested", "deep", "added.go")); err != nil {
		t.Fatal(err)
	}
	wantPatternBuild(t, dir, true)
	wantPatternBuild(t, dir, false)
}

func TestEmptyGlobAndIrrelevantFilesDoNotCauseSpuriousBuilds(t *testing.T) {
	dir := patternProject(t, "src/*.go")
	wantPatternBuild(t, dir, true)
	wantPatternBuild(t, dir, false)
	writeFile(t, dir, "src/deep/ignored.go", "outside wildcard depth")
	writeFile(t, dir, "src/ignored.txt", "outside wildcard suffix")
	wantPatternBuild(t, dir, false)
	writeFile(t, dir, "src/match.go", "new selection")
	wantPatternBuild(t, dir, true)
	if err := os.Remove(filepath.Join(dir, "src", "match.go")); err != nil {
		t.Fatal(err)
	}
	wantPatternBuild(t, dir, true)
	wantPatternBuild(t, dir, false)
}

func TestBuildGlobsRelativeToSelectedBuildFile(t *testing.T) {
	dir := t.TempDir()
	project := patternProject(t, "src/**/*.go")
	writeFile(t, dir, "src/irrelevant.go", "outside project")
	file := filepath.Join(project, "forge.build")
	wantPatternBuild(t, dir, true, "-f", file)
	wantPatternBuild(t, dir, false, "-f", file)
	writeFile(t, dir, "src/irrelevant.go", "still outside project")
	wantPatternBuild(t, dir, false, "-f", file)
	writeFile(t, project, "src/nested/match.go", "in project")
	wantPatternBuild(t, dir, true, "-f", file)
}
