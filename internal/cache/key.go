package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strconv"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
	"github.com/DanielMellen-University/Forge/internal/state"
)

// Key returns the content key for a task about to run. It covers the
// task name, its commands and explicit environment, the path and contents of every input, the
// declared output paths, and any extra strings the caller adds, such
// as environment settings or a build profile. Changing any of them
// gives a different key, so the cache misses and the task reruns.
//
// before is the snapshot taken before the run; only its execution hash
// and input hashes are used, never the old output hashes.
func Key(task string, before state.TaskState, outputs []string, extra ...string) string {
	h := sha256.New()
	write := func(s string) {
		h.Write([]byte(strconv.Itoa(len(s))))
		h.Write([]byte{':'})
		h.Write([]byte(s))
		h.Write([]byte{'\n'})
	}
	write("forge-cache-v1")
	write(task)
	write(before.Commands)
	inputs := make([]string, 0, len(before.Inputs))
	for p := range before.Inputs {
		inputs = append(inputs, p)
	}
	sort.Strings(inputs)
	for _, p := range inputs {
		write("in " + p)
		write(before.Inputs[p])
	}
	outs := make([]string, 0, len(outputs))
	for _, o := range outputs {
		outs = append(outs, buildfile.CleanPath(o))
	}
	sort.Strings(outs)
	for _, o := range outs {
		write("out " + o)
	}
	for _, e := range extra {
		write("extra " + e)
	}
	return hex.EncodeToString(h.Sum(nil))
}
