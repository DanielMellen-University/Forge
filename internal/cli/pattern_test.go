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
	// --no-cache: these tests cover pattern rebuild decisions. With
	// the output cache on, returning to an earlier input set restores
	// the earlier output instead of rerunning the task.
	code, _, errb := run(t, dir, append([]string{"build", "--no-cache"}, args...)...)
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

func TestBuildGlobsIncludeNewlyGeneratedInputs(t *testing.T) {
	src := "default app\n" +
		"task app {\n inputs = [\"gen/**/*.txt\"]\n outputs = [\"out.txt\"]\n command = [" + helper("copy", "gen/nested/source.txt", "out.txt") + "]\n}\n" +
		"task gen {\n inputs = [\"source.txt\"]\n outputs = [\"gen/nested/source.txt\"]\n command = [" + helper("copy", "source.txt", "gen/nested/source.txt") + "]\n}\n"
	dir := writeBuild(t, src)
	writeFile(t, dir, "source.txt", "generated")
	code, _, output := run(t, dir, "build", "-j", "2")
	gen, app := strings.Index(output, "forge: running gen"), strings.Index(output, "forge: running app")
	if code != ExitOK || gen < 0 || app <= gen {
		t.Fatalf("consumer ran before its producer: exit %d, stderr %q", code, output)
	}
	data, err := os.ReadFile(filepath.Join(dir, "out.txt"))
	if err != nil || string(data) != "generated" {
		t.Fatalf("output %q, err %v", data, err)
	}
	wantPatternBuild(t, dir, false)
}
