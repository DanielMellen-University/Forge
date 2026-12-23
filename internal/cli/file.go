package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"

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

// parseFlagsAnywhere parses flags that appear before or after positional
// arguments, and returns the positional arguments in order. The names in
// valueFlags, plus f and file, take the following argument as their
// value when it is not attached with =. Other flags must be boolean or
// use =.
func parseFlagsAnywhere(fs *flag.FlagSet, args []string, stderr io.Writer, valueFlags ...string) (rest []string, done bool, code int) {
	takesValue := map[string]bool{"f": true, "file": true}
	for _, name := range valueFlags {
		takesValue[name] = true
	}
	var flags []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			rest = append(rest, args[i+1:]...)
			break
		}
		if len(a) < 2 || a[0] != '-' {
			rest = append(rest, a)
			continue
		}
		name := strings.TrimLeft(a, "-")
		key, value, assigned := strings.Cut(name, "=")
		if opt := fs.Lookup(key); opt != nil {
			if settings, ok := opt.Value.(*settingOverrides); ok {
				if a != "-"+name && a != "--"+name {
					fmt.Fprintf(stderr, "forge %s: --set: invalid flag spelling\n", fs.Name())
					return nil, true, ExitUsage
				}
				// flag.FlagSet would print the full malformed value on
				// error. Consume this value here, without echoing it.
				if !assigned && i+1 < len(args) {
					i++
					value = args[i]
				}
				if err := settings.Set(value); err != nil {
					fmt.Fprintf(stderr, "forge %s: --set: %v\n", fs.Name(), err)
					return nil, true, ExitUsage
				}
				continue
			}
		}
		flags = append(flags, a)
		if !strings.Contains(name, "=") && takesValue[name] && i+1 < len(args) {
			i++
			flags = append(flags, args[i])
		}
	}
	if done, code := parseFlags(fs, flags, stderr); done {
		return nil, true, code
	}
	return rest, false, ExitOK
}
