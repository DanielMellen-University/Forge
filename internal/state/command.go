package state

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
)

// CommandHash returns a SHA-256 of the commands of t, in order. Each
// argument is written with its length, so ["a b"] and ["a", "b"] give
// different hashes, and so do a changed argument order or a changed
// number of commands.
func CommandHash(t *buildfile.Task) string {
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
	return hex.EncodeToString(h.Sum(nil))
}
