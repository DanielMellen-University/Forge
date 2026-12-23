package buildfile

import "testing"

func TestParseSettingDeclarations(t *testing.T) {
	f, err := Parse("forge.build", []byte("setting mode = release\nsetting label = \"spaced text\"\nsetting empty = \"\""))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Settings) != 3 {
		t.Fatalf("got %d settings", len(f.Settings))
	}
	for i, want := range []string{"release", "spaced text", ""} {
		setting := f.Settings[i]
		if setting.Value.Text != want || setting.Name.Pos.Line != i+1 || setting.Name.Pos.Col != 9 {
			t.Errorf("setting %d = %+v; want value %q and name at line %d col 9", i, setting, want, i+1)
		}
	}
}

func TestParseTaskEnvironmentLiterals(t *testing.T) {
	const src = "task build {\n  env FIRST = \"value=with equals\"\n  env EMPTY = \"\" }\ntask other {}\n"
	f, err := Parse("forge.build", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	bindings := f.Task("build").Env
	if len(bindings) != 2 || f.Task("other").Env != nil {
		t.Fatalf("unexpected task bindings: %+v", bindings)
	}
	if bindings[0].Name.Text != "FIRST" || bindings[0].Value.Text != "value=with equals" || bindings[1].Value.Text != "" {
		t.Fatalf("unexpected environment literals: %+v", bindings)
	}
}
