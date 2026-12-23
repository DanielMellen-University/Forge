package main

import (
	"os"
	"strings"
)

func join(left, right string) (string, error) {
	var report strings.Builder
	report.WriteString("Forge pipeline report\n\n")
	for _, path := range []string{left, right} {
		data, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		report.WriteString(strings.TrimRight(string(data), "\r\n"))
		report.WriteString("\n\n")
	}
	return report.String(), nil
}
