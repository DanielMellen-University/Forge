package buildfile

import "testing"

const sample = `# build the app
default app

task gen {
    outputs = ["gen/version.txt"]
    command = ["go", "run", "./tools/gen"]
}

task app {
    deps = [gen]
    inputs = [
        "main.go",
        "gen/version.txt",
    ]
    outputs = ["bin/app"]
    command = ["go", "build", "-o", "bin/app", "."]
    command = ["./bin/app", "--version"]
}
`

func texts(vs []Value) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = v.Text
	}
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestParseSample(t *testing.T) {
	f, err := Parse("forge.build", []byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	if f.Default == nil || f.Default.Text != "app" {
		t.Fatalf("default: got %+v", f.Default)
	}
	if len(f.Tasks) != 2 {
		t.Fatalf("got %d tasks, want 2", len(f.Tasks))
	}
	gen, app := f.Tasks[0], f.Tasks[1]
	if gen.Name != "gen" || app.Name != "app" {
		t.Fatalf("task order: %s, %s", gen.Name, app.Name)
	}
	if !equal(texts(gen.Outputs), []string{"gen/version.txt"}) {
		t.Errorf("gen outputs: %v", texts(gen.Outputs))
	}
	if len(gen.Commands) != 1 || !equal(texts(gen.Commands[0].Args), []string{"go", "run", "./tools/gen"}) {
		t.Errorf("gen commands: %+v", gen.Commands)
	}
	if !equal(texts(app.Deps), []string{"gen"}) {
		t.Errorf("app deps: %v", texts(app.Deps))
	}
	if !equal(texts(app.Inputs), []string{"main.go", "gen/version.txt"}) {
		t.Errorf("app inputs: %v", texts(app.Inputs))
	}
	if len(app.Commands) != 2 || !equal(texts(app.Commands[1].Args), []string{"./bin/app", "--version"}) {
		t.Errorf("app commands: %+v", app.Commands)
	}
	if f.Task("app") != app || f.Task("missing") != nil {
		t.Errorf("Task lookup failed")
	}
	if app.Pos.Line != 9 || app.Pos.Col != 6 {
		t.Errorf("app position %s, want line 9 col 6", app.Pos)
	}
}

func TestParseEmptyTaskAndTrailingComma(t *testing.T) {
	f, err := Parse("t.build", []byte("task clean {\n}\ntask x { inputs = [\"a\", \"b\",] }"))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Tasks) != 2 || len(f.Tasks[0].Commands) != 0 {
		t.Fatalf("unexpected tasks: %+v", f.Tasks)
	}
	if !equal(texts(f.Tasks[1].Inputs), []string{"a", "b"}) {
		t.Errorf("inputs: %v", texts(f.Tasks[1].Inputs))
	}
}

func TestParseSyntaxErrors(t *testing.T) {
	cases := []struct {
		src  string
		want string
	}{
		{"task app {\n  comand = [\"x\"]\n}\n", `t.build:2:3: unknown task key "comand"`},
		{"task {\n}\n", `t.build:1:6: expected a task name, found '{'`},
		{"task app\n", `t.build:1:9: expected '{', found end of line`},
		{"task app {\n  inputs [\"a\"]\n}\n", `t.build:2:10: expected '=', found '['`},
		{"task app {\n  inputs = \"a\"\n}\n", `t.build:2:12: expected '[', found string "a"`},
		{"task app {\n  inputs = [\"a\" \"b\"]\n}\n", `t.build:2:17: expected ',' or ']', found string "b"`},
		{"task app {\n  inputs = [\"a\"] junk\n}\n", `t.build:2:18: expected end of line, found identifier "junk"`},
		{"task app {\n", `t.build:1:6: task "app" is missing its closing '}'`},
		{"build app\n", `t.build:1:1: unknown statement "build", expected 'task', 'default', 'setting', or 'profile'`},
		{"default app\ndefault gen\n", `t.build:2:1: default is set more than once`},
		{"default\n", `t.build:1:8: expected a task name after 'default', found end of line`},
		{"}\n", `t.build:1:1: expected 'task', 'default', 'setting', or 'profile', found '}'`},
		{"task app {\n  inputs = [\"a\"]\n  inputs = [\"b\"]\n}\n", `t.build:3:3: key "inputs" is set more than once in task "app"`},
		{"task app {\n  command = []\n}\n", `t.build:2:3: command in task "app" has no arguments`},
		{"task app {\n  inputs = [,]\n}\n", `t.build:2:13: expected a string, found ','`},
	}
	for _, c := range cases {
		_, err := Parse("t.build", []byte(c.src))
		if err == nil {
			t.Errorf("%q: no error, want %q", c.src, c.want)
			continue
		}
		if err.Error() != c.want {
			t.Errorf("%q:\n got %q\nwant %q", c.src, err.Error(), c.want)
		}
	}
}
