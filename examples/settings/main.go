package main

import (
	"fmt"
	"os"
)

func main() {
	if err := os.MkdirAll("bin", 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	message := fmt.Sprintf("%s, %s!\n", os.Getenv("FORGE_GREETING"), os.Getenv("FORGE_AUDIENCE"))
	if err := os.WriteFile("bin/message.txt", []byte(message), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
