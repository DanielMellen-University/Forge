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
