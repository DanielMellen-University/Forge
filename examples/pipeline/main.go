package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	switch {
	case len(args) == 3 && args[0] == "collect":
		edition := os.Getenv("FORGE_DEMO_EDITION")
		report, err := collect(os.DirFS(args[1]), edition)
		if err != nil {
			return err
		}
		return writeReport(args[2], report)
	case len(args) == 4 && args[0] == "join":
		report, err := join(args[1], args[2])
		if err != nil {
			return err
		}
		return writeReport(args[3], report)
	default:
		return fmt.Errorf("usage: pipeline collect <source> <out> | join <left> <right> <out>")
	}
}

func writeReport(path, report string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(report), 0o644)
}
