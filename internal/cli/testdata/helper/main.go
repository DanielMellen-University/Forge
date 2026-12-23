// helper is a small portable command used by the runner tests.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		os.Exit(2)
	}
	switch args[0] {
	case "echo":
		fmt.Fprintln(os.Stdout, strings.Join(args[1:], " "))
	case "pwd":
		wd, _ := os.Getwd()
		fmt.Fprintln(os.Stdout, filepath.Base(wd))
	case "append":
		f, err := os.OpenFile(args[1], os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(4)
		}
		fmt.Fprintln(f, args[2])
		f.Close()
	case "copy":
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(4)
		}
		if err := os.MkdirAll(filepath.Dir(args[2]), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(4)
		}
		if err := os.WriteFile(args[2], data, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(4)
		}
	case "envwrite":
		value, present := os.LookupEnv(args[1])
		if !present {
			os.Exit(6)
		}
		if err := os.WriteFile(args[2], []byte(value), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(4)
		}
	case "touch":
		if err := os.MkdirAll(filepath.Dir(args[1]), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(4)
		}
		if err := os.WriteFile(args[1], []byte("done\n"), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(4)
		}
	case "waitfor":
		deadline := time.Now().Add(10 * time.Second)
		for {
			if _, err := os.Stat(args[1]); err == nil {
				break
			}
			if time.Now().After(deadline) {
				fmt.Fprintln(os.Stderr, "timed out waiting for", args[1])
				os.Exit(5)
			}
			time.Sleep(10 * time.Millisecond)
		}
	case "sleep":
		ms, err := strconv.Atoi(args[1])
		if err != nil {
			os.Exit(2)
		}
		time.Sleep(time.Duration(ms) * time.Millisecond)
	case "fail":
		fmt.Fprintln(os.Stderr, "helper failed")
		os.Exit(3)
	default:
		os.Exit(2)
	}
}
