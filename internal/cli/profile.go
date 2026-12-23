package cli

import (
	"flag"
	"fmt"
	"io"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
)

type profileSelection struct {
	name     string
	provided bool
}

func (p *profileSelection) String() string { return "" }

func (p *profileSelection) Set(name string) error {
	p.name, p.provided = name, true
	return nil
}

func profileFlag(fs *flag.FlagSet) *profileSelection {
	choice := new(profileSelection)
	fs.Var(choice, "profile", "select a named build profile")
	return choice
}

func (p profileSelection) apply(command string, file *buildfile.File, stderr io.Writer) (*buildfile.File, int) {
	if p.provided && p.name == "" {
		fmt.Fprintf(stderr, "forge %s: --profile needs a declared profile name\n", command)
		return nil, ExitUsage
	}
	selected, err := file.SelectProfile(p.name)
	if err != nil {
		fmt.Fprintf(stderr, "forge %s: %v\n", command, err)
		return nil, ExitUsage
	}
	return selected, ExitOK
}
