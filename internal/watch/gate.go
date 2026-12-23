// Package watch decides when stable changes should start another build.
package watch

import "maps"

// Snapshot identifies a build file and the content of its watched inputs.
type Snapshot struct {
	BuildFile string
	Inputs    map[string]string
}

func (s Snapshot) equal(other Snapshot) bool {
	return s.BuildFile == other.BuildFile && maps.Equal(s.Inputs, other.Inputs)
}

// gate tracks the last snapshot sent to the build runner.
type gate struct {
	last *Snapshot
}

func (g *gate) accept(s Snapshot) bool {
	if g.last != nil && g.last.equal(s) {
		return false
	}
	g.last = &s
	return true
}
