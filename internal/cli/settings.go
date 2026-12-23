package cli

import (
	"flag"
	"fmt"
	"strings"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
)

type settingOverrides map[string]string

func (o *settingOverrides) String() string { return "" }

func (o *settingOverrides) Set(arg string) error {
	name, value, ok := strings.Cut(arg, "=")
	if !ok || !buildfile.ValidSettingName(name) {
		return fmt.Errorf("expected NAME=VALUE with a valid setting name")
	}
	if strings.ContainsRune(value, 0) {
		return fmt.Errorf("setting value contains a NUL byte")
	}
	if *o == nil {
		*o = make(settingOverrides)
	}
	(*o)[name] = value
	return nil
}

func settingsFlag(fs *flag.FlagSet) *settingOverrides {
	o := new(settingOverrides)
	fs.Var(o, "set", "override a build setting (NAME=VALUE, repeatable)")
	return o
}
