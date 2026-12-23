package buildfile

import (
	"strings"
	"testing"
)

func check(t *testing.T, src string) []string {
	t.Helper()
	f, err := Parse("t.build", []byte(src))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var msgs []string
	for _, e := range Validate(f) {
		msgs = append(msgs, e.Error())
	}
	return msgs
}

func wantErrors(t *testing.T, src string, want ...string) {
	t.Helper()
	got := check(t, src)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("source %q:\n got %q\nwant %q", src, got, want)
	}
}

func TestValidateDuplicateTask(t *testing.T) {
	wantErrors(t, "task app {\n}\ntask lib {\n}\ntask app {\n}\n",
		`t.build:5:6: task "app" is defined more than once (first at line 1)`)
}

func TestValidateUniqueTasks(t *testing.T) {
	wantErrors(t, "task app {\n}\ntask lib {\n}\n")
}

func TestValidateDefaultUnknown(t *testing.T) {
	wantErrors(t, "default ap\ntask app {\n}\n",
		`t.build:1:9: default task "ap" is not defined`)
	wantErrors(t, "default app\ntask app {\n}\n")
}

func TestValidateDeps(t *testing.T) {
	wantErrors(t, "task app {\n  deps = [gen, lib, gen]\n}\ntask gen {\n}\n",
		`t.build:2:16: task "app" depends on unknown task "lib"`,
		`t.build:2:21: task "app" lists dependency "gen" more than once`)
}

func TestValidatePaths(t *testing.T) {
	wantErrors(t, "task app {\n  inputs = [\"/etc/hosts\", \"ok.go\"]\n  outputs = [\"../out\"]\n}\n",
		`t.build:2:13: inputs of task "app": path is absolute, use a path relative to the build file: "/etc/hosts"`,
		`t.build:3:14: outputs of task "app": path contains '..', paths must stay inside the build file's folder: "../out"`)
}

func TestValidateOutputs(t *testing.T) {
	wantErrors(t, "task a {\n  outputs = [\"bin/app\", \"./bin/app\"]\n}\ntask b {\n  outputs = [\"bin/app\"]\n}\n",
		`t.build:2:25: task "a" lists output "./bin/app" more than once`,
		`t.build:5:14: output "bin/app" of task "b" is already an output of task "a"`)
}

func TestValidateEmptyProgram(t *testing.T) {
	wantErrors(t, "task a {\n  command = [\"\", \"x\"]\n}\n",
		`t.build:2:14: command in task "a" has an empty program name`)
}

func TestValidateRecursiveInputPattern(t *testing.T) {
	wantErrors(t, "task app { inputs = [\"src/**/*.go\", \"src/a*b.go\"] }\n")
	wantErrors(t, "task app {\n  inputs = [\"src/**.go\", \"src/***/x\"]\n}\n",
		"t.build:2:13: inputs of task \"app\": recursive wildcard '**' must be a whole path segment: \"src/**.go\"",
		"t.build:2:26: inputs of task \"app\": recursive wildcard '**' must be a whole path segment: \"src/***/x\"")
}
