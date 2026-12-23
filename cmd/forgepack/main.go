// forgepack assembles local release archives. It never creates a tag or uploads files.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"

	"github.com/DanielMellen-University/Forge/internal/releaseprep"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("forgepack", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", ".", "checkout containing release documents")
	binary := fs.String("binary", "", "path to the prebuilt Forge executable")
	output := fs.String("out", "", "existing directory for local candidate files")
	goos := fs.String("os", runtime.GOOS, "target OS: linux or windows")
	arch := fs.String("arch", runtime.GOARCH, "target architecture: amd64")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: forgepack -binary FILE -out DIR [-root CHECKOUT] [-os linux|windows] [-arch amd64]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 || *binary == "" || *output == "" {
		fs.Usage()
		return 2
	}
	target := releaseprep.Target{OS: *goos, Arch: *arch}
	payload, err := releaseprep.Load(*root, *binary, target)
	if err != nil {
		fmt.Fprintf(stderr, "forgepack: %v\n", err)
		return 1
	}
	archive, checksum, err := releaseprep.WriteCandidate(*output, target, payload)
	if err != nil {
		fmt.Fprintf(stderr, "forgepack: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Prepared local candidate: %s\nChecksum: %s\n", archive, checksum)
	return 0
}
