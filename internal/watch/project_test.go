package watch

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func write(t *testing.T, dir, path, text string) string {
	t.Helper()
	path = filepath.Join(dir, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadPlanUsesSelectedFileAndTarget(t *testing.T) {
	dir := t.TempDir()
	path := write(t, dir, "nested/alt.build", "default usual\ntask base {}\ntask usual { deps = [base] }\ntask other {}\n")
	p, err := readPlan(path, "")
	if err != nil || p.target != "usual" || p.dir != filepath.Dir(path) || !slices.Equal(p.order, []string{"base", "usual"}) {
		t.Fatalf("default plan: %+v, %v", p, err)
	}
	p, err = readPlan(path, "other")
	if err != nil || !slices.Equal(p.order, []string{"other"}) {
		t.Fatalf("explicit plan: %+v, %v", p, err)
	}
}

func TestReadPlanReportsLocatedGraphErrors(t *testing.T) {
	path := write(t, t.TempDir(), "watch.build", "default a\ntask a { deps = [a] }\n")
	_, err := readPlan(path, "")
	if err == nil || !strings.Contains(err.Error(), "watch.build: dependency cycle: a -> a") {
		t.Fatalf("unlocated cycle error: %v", err)
	}
}

func TestPathsFollowsTargetDependenciesAndExpandsGlobs(t *testing.T) {
	dir := t.TempDir()
	path := write(t, dir, "forge.build", "default a\ntask a {\n deps = [b]\n inputs = [\"src/**/*.go\", \"missing.txt\"]\n}\ntask b { inputs = [\"asset.txt\"] }\ntask unused { inputs = [\"irrelevant.txt\"] }\n")
	write(t, dir, "src/root.go", "a")
	write(t, dir, "src/deep/item.go", "b")
	write(t, dir, "src/deep/item.txt", "not matched")
	p, err := readPlan(path, "")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := p.paths(); err != nil || !slices.Equal(got, []string{"asset.txt", "missing.txt", "src/deep/item.go", "src/root.go"}) {
		t.Fatalf("paths: %v, %v", got, err)
	}
}

func TestPathsIgnoreReachableGeneratedOutputs(t *testing.T) {
	dir := t.TempDir()
	path := write(t, dir, "forge.build", "default a\ntask a { inputs = [\"gen/*.txt\"] }\ntask b {\n inputs = [\"template.txt\"]\n outputs = [\"./gen//produced.txt\"]\n}\n")
	write(t, dir, "gen/produced.txt", "generated")
	write(t, dir, "gen/source.txt", "hand edited")
	p, err := readPlan(path, "")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := p.paths(); err != nil || !slices.Equal(got, []string{"gen/source.txt", "template.txt"}) {
		t.Fatalf("paths: %v, %v", got, err)
	}
}

func TestHashInputNoticesSameSizeContentChangeAndMissingPath(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "source.txt", "one")
	before, err := hashInput(dir, "source.txt")
	if err != nil {
		t.Fatal(err)
	}
	write(t, dir, "source.txt", "two")
	after, err := hashInput(dir, "source.txt")
	if err != nil || after == before {
		t.Fatalf("content change hash: %q -> %q: %v", before, after, err)
	}
	if err := os.Remove(filepath.Join(dir, "source.txt")); err != nil {
		t.Fatal(err)
	}
	missing, err := hashInput(dir, "source.txt")
	if err != nil || missing == after {
		t.Fatalf("removal hash: %q -> %q: %v", after, missing, err)
	}
	if _, err := hashInput(dir, "."); err == nil {
		t.Fatal("directory must not be hashed as an input file")
	}
}

func TestObserveTracksConfigAndInputContentSeparately(t *testing.T) {
	dir := t.TempDir()
	src := "default a\ntask a { inputs = [\"src/*.txt\"] }\n"
	path := write(t, dir, "forge.build", src)
	write(t, dir, "src/a.txt", "a")
	first, err := Observe(path, "")
	if err != nil || first.Snapshot.BuildFile != src || first.File.Task("a") == nil || first.Snapshot.Inputs["src/a.txt"] == "" {
		t.Fatalf("initial snapshot: %+v, %v", first, err)
	}
	write(t, dir, "src/b.txt", "b")
	second, err := Observe(path, "")
	if err != nil || first.Snapshot.equal(second.Snapshot) || second.Snapshot.BuildFile != src || second.Snapshot.Inputs["src/b.txt"] == "" {
		t.Fatalf("expanded snapshot: %+v, %v", second, err)
	}
}

func TestObserveProfileUsesSelectedRootAndIgnoresSiblingArtifacts(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "forge.build")
	src := `default dev
profile release { default ship }
task dev { inputs = ["dev.txt"] }
task ship { inputs = ["**/*.txt", "{{out}}/explicit.txt"] }
`
	for file, content := range map[string]string{
		"forge.build": src, "source.txt": "base source", "forge-out/debug/foreign.txt": "debug artifact",
		"forge-out/release/explicit.txt": "explicit release input", "forge-out/release/implicit.txt": "unlisted",
	} {
		full := filepath.Join(dir, filepath.FromSlash(file))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	project, err := ObserveProfile(path, "", "release")
	if err != nil || project.Target != "ship" || project.File.ProfileName() != "release" {
		t.Fatalf("project=%+v err=%v", project, err)
	}
	if inputs := project.Snapshot.Inputs; len(inputs) != 2 || inputs["source.txt"] == "" ||
		inputs["forge-out/release/explicit.txt"] == "" {
		t.Fatalf("wrong watched inputs: %+v", inputs)
	}
	if _, err := os.Stat(filepath.Join(dir, ".forge")); !os.IsNotExist(err) {
		t.Fatalf("observation wrote state: %v", err)
	}
}
