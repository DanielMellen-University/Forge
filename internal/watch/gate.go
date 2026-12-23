// Package watch decides when stable changes should start another build.
package watch

import (
	"maps"
	"time"
)

// Snapshot identifies a build file and the content of its watched inputs.
type Snapshot struct {
	BuildFile string
	Inputs    map[string]string
}

func (s Snapshot) equal(other Snapshot) bool {
	return s.BuildFile == other.BuildFile && maps.Equal(s.Inputs, other.Inputs)
}

// gate tracks the last snapshot sent to the build runner and any candidate.
type gate struct {
	last    *Snapshot
	pending *Snapshot
	since   time.Time
	quiet   time.Duration
}

func (g *gate) accept(now time.Time, s Snapshot) bool {
	if g.last != nil {
		if g.last.equal(s) {
			g.pending = nil
			return false
		}
		if g.pending == nil || !g.pending.equal(s) {
			g.pending = &s
			g.since = now
		}
		if now.Sub(g.since) < g.quiet {
			return false
		}
	}
	g.last, g.pending = &s, nil
	return true
}
