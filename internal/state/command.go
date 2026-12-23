package state

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strconv"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
)

// CommandHash returns a SHA-256 of the commands of t, in order. Each
// argument is written with its length, so ["a b"] and ["a", "b"] give
// different hashes, and so do a changed argument order or a changed
// number of commands.
func CommandHash(t *buildfile.Task) string {
	return ExecutionHash(t, nil)
}

// ExecutionHash includes explicit child environment assignments in a
// deterministic digest. No-environment tasks keep their existing hash.
func ExecutionHash(t *buildfile.Task, env []string) string {
	h := sha256.New()
	for _, c := range t.Commands {
		h.Write([]byte(strconv.Itoa(len(c.Args))))
		h.Write([]byte{':'})
		for _, a := range c.Args {
			h.Write([]byte(strconv.Itoa(len(a.Text))))
			h.Write([]byte{':'})
			h.Write([]byte(a.Text))
		}
		h.Write([]byte{'\n'})
	}
	if len(env) > 0 {
		// Command records begin with a decimal argument count. This
		// distinct marker and length framing prevent ambiguity.
		h.Write([]byte("\x00forge-env-v1\n"))
		entries := slices.Clone(env)
		slices.Sort(entries)
		for _, assignment := range entries {
			h.Write([]byte(strconv.Itoa(len(assignment))))
			h.Write([]byte{':'})
			h.Write([]byte(assignment))
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}
