package main

import (
	"fmt"
	"io/fs"
	"strings"
)

func collect(source fs.FS, edition string) (string, error) {
	var report strings.Builder
	fmt.Fprintf(&report, "Edition: %s\n", edition)
	err := fs.WalkDir(source, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.Type().IsRegular() || !strings.HasSuffix(path, ".txt") {
			return nil
		}
		text, err := fs.ReadFile(source, path)
		if err != nil {
			return err
		}
		normalized := strings.ReplaceAll(string(text), "\r\n", "\n")
		fmt.Fprintf(&report, "%s: %s\n", path, strings.TrimSpace(normalized))
		return nil
	})
	if err != nil {
		return "", err
	}
	return report.String(), nil
}
