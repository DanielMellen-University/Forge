package cli

import (
	"flag"
	"fmt"
	"io"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
)

// fileFlag adds the -f option shared by commands that read a build file.
func fileFlag(fs *flag.FlagSet) *string {
	return fs.String("f", buildfile.DefaultName, "build file to read")
}

// parseFlags parses args for a command. It returns done when the
// command should stop, for example after -h.
func parseFlags(fs *flag.FlagSet, args []string, stderr io.Writer) (done bool, code int) {
	fs.SetOutput(io.Discard)
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			fs.SetOutput(stderr)
			fs.Usage()
			return true, ExitOK
		}
		fmt.Fprintf(stderr, "forge %s: %v\n", fs.Name(), err)
		return true, ExitUsage
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "forge %s: unexpected argument %q\n", fs.Name(), fs.Arg(0))
		return true, ExitUsage
	}
	return false, ExitOK
}
