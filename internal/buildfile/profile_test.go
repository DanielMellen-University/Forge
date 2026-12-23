package buildfile

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestParseProfileDefaultSelections(t *testing.T) {
	file, err := Parse("profile.build", []byte(`
profile debug { default dev }
profile release {
    # profile can select different commands via its root task
    default package
}
task dev {}
task package {}
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(file.Profiles) != 2 || file.Profiles[0].Name.Text != "debug" ||
		file.Profiles[0].Default.Text != "dev" || file.Profiles[1].Default.Text != "package" {
		t.Fatalf("profiles not parsed: %+v", file.Profiles)
	}
}

func TestProfileDuplicateDefaultIsLocated(t *testing.T) {
	_, err := Parse("profile.build", []byte("profile debug {\n default one\n default two\n}\n"))
	if err == nil || !strings.Contains(err.Error(), "profile.build:3:2: profile default is set more than once") {
		t.Fatalf("parse error = %v", err)
	}
}

func TestParseProfileSettingsAndEnvironment(t *testing.T) {
	file, err := Parse("profile.build", []byte(`profile debug {
    setting mode = "debug value"
    env MODE = setting mode default fallback
    env EMPTY = ""
    default app
}
profile release { setting mode = release }
`))
	if err != nil {
		t.Fatal(err)
	}
	p := file.Profiles[0]
	if len(p.Settings) != 1 || p.Settings[0].Name.Text != "mode" || p.Settings[0].Value.Text != "debug value" ||
		len(p.Env) != 2 || p.Env[0].Setting.Text != "mode" || p.Env[0].Value.Text != "fallback" ||
		p.Env[1].Setting != nil || p.Env[1].Value.Text != "" || file.Profiles[1].Settings[0].Value.Text != "release" {
		t.Fatalf("profile configuration was not preserved: %+v", p)
	}
}

func TestValidateProfilesPortablyAndWithoutValueEcho(t *testing.T) {
	_, err := ParseValidated("profile.build", []byte(`profile release { default missing }
profile release {}
profile default {}
profile COM1 {}
profile aux {}
profile debug {
    setting mode = one
    setting mode = synthetic-secret
    env Mode = setting missing
    env MODE = synthetic-secret
}
`))
	if err == nil {
		t.Fatal("accepted invalid profiles")
	}
	for _, want := range []string{"default task \"missing\"", "profile \"release\" is defined more than once",
		"reserved profile name \"default\"", "reserved profile name \"COM1\"", "reserved profile name \"aux\"",
		"setting \"mode\" is defined more than once", "setting \"missing\" is not declared",
		"environment variable \"MODE\" is set more than once"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error did not contain %q: %v", want, err)
		}
	}
	if strings.Contains(err.Error(), "synthetic-secret") {
		t.Fatal("validation exposed a setting value")
	}
}

func TestSelectProfileChoosesRootWithoutChangingSource(t *testing.T) {
	file, err := ParseValidated("p.build", []byte(`default common
task common {}
task release-task {}
profile debug {}
profile release { default release-task }
`))
	if err != nil {
		t.Fatal(err)
	}
	release, err := file.SelectProfile("release")
	if err != nil || release.Default.Text != "release-task" ||
		release.ProfileName() != "release" || release.ProfileOutputRoot() != "forge-out/release" {
		t.Fatalf("release = %+v, %v", release, err)
	}
	debug, err := file.SelectProfile("debug")
	if err != nil || debug.Default.Text != "common" || debug.ProfileOutputRoot() != "forge-out/debug" {
		t.Fatalf("debug = %+v, %v", debug, err)
	}
	ordinary, err := file.SelectProfile("")
	if err != nil || ordinary.Default.Text != "common" || ordinary.ProfileOutputRoot() != "forge-out/default" {
		t.Fatalf("ordinary = %+v, %v", ordinary, err)
	}
	if file.Default.Text != "common" || len(file.Profiles) != 2 || file.ProfileOutputRoot() != "" {
		t.Fatal("source file was mutated during selection")
	}
	if _, err := file.SelectProfile("missing"); err == nil || err.Error() != "unknown profile \"missing\"" {
		t.Fatalf("unknown profile error = %v", err)
	}
}

func TestSelectProfileOverlaysSettingsAndEnvBelowCLI(t *testing.T) {
	file, err := ParseValidated("p.build", []byte(`setting mode = common
task app {
    env MODE = setting mode
    env CHECK = original
}
profile release {
    setting mode = optimized
    env check = selected
    env EXTRA = added
}
`))
	if err != nil {
		t.Fatal(err)
	}
	selected, err := file.SelectProfile("release")
	if err != nil {
		t.Fatal(err)
	}
	settings, err := ResolveSettings(selected, nil)
	if err != nil || settings["mode"] != "optimized" {
		t.Fatalf("profile settings = %v, %v", settings, err)
	}
	settings, err = ResolveSettings(selected, map[string]string{"mode": "CLI"})
	if err != nil || settings["mode"] != "CLI" {
		t.Fatalf("CLI settings = %v, %v", settings, err)
	}
	env, err := ResolveEnvironment(selected.Task("app"), settings)
	if err != nil || strings.Join(env, ",") != "CHECK=selected,EXTRA=added,MODE=CLI" {
		t.Fatalf("environment = %v, %v", env, err)
	}
	if file.Settings[0].Value.Text != "common" || file.Task("app").Env[1].Value.Text != "original" {
		t.Fatal("selection changed base environment or settings")
	}
}

func TestSelectProfileExpandsOutputPathsInputsAndCommandArgs(t *testing.T) {
	file, err := ParseValidated("p.build", []byte(`task app {
    inputs = ["{{out}}/src/**/*.go", "source.go"]
    outputs = ["{{out}}/app"]
    command = [tool, "--output={{out}}/app", "literal argument"]
}
profile debug {}
profile release {}
`))
	if err != nil {
		t.Fatal(err)
	}
	for _, choice := range []struct{ profile, dir string }{{"debug", "debug"}, {"release", "release"}, {"", "default"}} {
		selected, err := file.SelectProfile(choice.profile)
		if err != nil {
			t.Fatal(err)
		}
		task := selected.Task("app")
		root := "forge-out/" + choice.dir
		if task.Inputs[0].Text != root+"/src/**/*.go" || task.Inputs[1].Text != "source.go" ||
			task.Outputs[0].Text != root+"/app" || task.Commands[0].Args[1].Text != "--output="+root+"/app" ||
			task.Commands[0].Args[2].Text != "literal argument" {
			t.Fatalf("unexpected expanded task: %+v", task)
		}
	}
	if file.Task("app").Outputs[0].Text != "{{out}}/app" ||
		file.Task("app").Commands[0].Args[1].Text != "--output={{out}}/app" {
		t.Fatal("expansion modified source template")
	}
}

func TestProfileOutputDeclarationPolicy(t *testing.T) {
	for _, row := range []struct{ path, message string }{
		{"path/{{out}}/x", "first path component"},
		{"{{out}}/{{out}}/x", "first path component"},
		{"forge-out/release/x", "reserved for profile artifacts"},
		{"FORGE-OUT./release/x", "reserved for profile artifacts"},
		{".forge/cache/x", "reserved for build state"},
		{"{{out}}/con.txt", "not portable"},
		{"{{out}}/alias. /x", "not portable"},
		{"{{out}}/../release/x", "must stay inside"},
	} {
		src := "profile debug {}\ntask app { outputs = [\"" + row.path + "\"] }\n"
		if _, err := ParseValidated("p.build", []byte(src)); err == nil || !strings.Contains(err.Error(), row.message) {
			t.Errorf("path %q: location/policy error = %v, want %q", row.path, err, row.message)
		}
	}
	file, err := ParseValidated("p.build", []byte("profile debug {}\ntask app { outputs = [legacy] }\n"))
	if err != nil {
		t.Fatal(err)
	}
	active, err := file.SelectProfile("debug")
	if err != nil {
		t.Fatal(err)
	}
	if err := active.CheckProfileTaskOutputs(active.Task("app")); err == nil || !strings.Contains(err.Error(), "under {{out}}/") {
		t.Fatalf("named output policy: %v", err)
	}
	base, err := file.SelectProfile("")
	if err != nil || base.CheckProfileTaskOutputs(base.Task("app")) != nil {
		t.Fatalf("ordinary output should remain usable: %v", err)
	}
}

func TestProfileGlobsAvoidOtherArtifactTrees(t *testing.T) {
	fsys := fstest.MapFS{
		"a.go":                    &fstest.MapFile{Data: []byte("source")},
		"forge-out/debug/my.go":   &fstest.MapFile{Data: []byte("debug")},
		"forge-out/release/my.go": &fstest.MapFile{Data: []byte("release")},
	}
	got, err := ExpandProfileInputs(fsys, []Value{{Text: "**/*.go"}, {Text: "forge-out/debug/*.go"}}, "forge-out/debug")
	if err != nil || strings.Join(got, ",") != "a.go,forge-out/debug/my.go" {
		t.Fatalf("scoped paths = %v, %v", got, err)
	}
	if _, err := ExpandProfileInputs(fsys, []Value{{Text: "forge-out/release/*.go"}}, "forge-out/debug"); err == nil {
		t.Fatal("read a foreign profile's artifact path")
	}
	ordinary, err := ExpandInputs(fsys, []Value{{Text: "**/*.go"}})
	if err != nil || len(ordinary) != 3 {
		t.Fatalf("changed pre-profile glob behavior: %v, %v", ordinary, err)
	}
}

func TestProfilesRejectReservedWindowsDevicesWithoutOpeningThem(t *testing.T) {
	for _, name := range []string{
		"COM¹", "lPt².txt", "COM³.log", "CONIN$", "CONOUT$", "NUL .txt",
		"PRN.tar.gz", "aux /named.txt", "COM1:stream", "nested/LPT9/leaf.txt",
	} {
		for _, field := range []string{"inputs", "outputs"} {
			src := "profile debug {}\ntask app { " + field + " = [\"" + ProfileOutputToken + "/" + name + "\"] }\n"
			if _, err := ParseValidated("device.build", []byte(src)); err == nil ||
				!strings.Contains(err.Error(), "device.build:2:") {
				t.Errorf("%s %q was not rejected during parsing/validation: %v", field, name, err)
			}
		}
	}
	for _, name := range []string{"COM10.txt", "NUL-file.txt", "console.out", "auxiliary.txt"} {
		src := "profile debug {}\ntask app { outputs = [\"" + ProfileOutputToken + "/" + name + "\"] }\n"
		if _, err := ParseValidated("ordinary.build", []byte(src)); err != nil {
			t.Errorf("ordinary name %q was rejected: %v", name, err)
		}
	}
	virtual := fstest.MapFS{"NUL .txt": &fstest.MapFile{}}
	if _, err := ExpandProfileInputs(virtual, []Value{{Text: "*.txt"}}, "forge-out/debug"); err == nil ||
		!strings.Contains(err.Error(), "reserved Windows device") {
		t.Fatalf("profile glob accepted a device name: %v", err)
	}
}

func TestProfileInputsRejectWindowsPathAliasesBeforeUse(t *testing.T) {
	for _, path := range []string{
		"{{out}}/.. /release/sibling.txt",
		"{{out}}/folder./result.txt",
		"{{out}}/result.txt:stream",
	} {
		src := "profile debug {}\ntask app { inputs = [\"" + path + "\"] }\n"
		if _, err := ParseValidated("alias.build", []byte(src)); err == nil ||
			!strings.Contains(err.Error(), "input path is not portable") {
			t.Errorf("input %q: got %v", path, err)
		}
	}
	virtual := fstest.MapFS{"folder./result.txt": &fstest.MapFile{}}
	if _, err := ExpandProfileInputs(virtual, []Value{{Text: "**/*.txt"}}, "forge-out/debug"); err == nil ||
		!strings.Contains(err.Error(), "nonportable filesystem name") {
		t.Fatalf("expected scoped glob to reject an alias component: %v", err)
	}
}
