package graph

import (
	"fmt"
	"strings"
)

// CycleError reports a dependency cycle as the tasks along it, starting
// and ending with the same task.
type CycleError struct {
	Path []string
}

func (e *CycleError) Error() string {
	return "dependency cycle: " + strings.Join(e.Path, " -> ")
}

// Order returns all tasks so that every task comes after the tasks it
// depends on. When several tasks are ready, the one declared first in
// the build file comes first. A cycle returns a *CycleError.
func (g *Graph) Order() ([]string, error) {
	return g.order(g.names)
}

// order sorts the given tasks, which must be closed under dependencies.
func (g *Graph) order(tasks []string) ([]string, error) {
	in := map[string]bool{}
	for _, n := range tasks {
		in[n] = true
	}
	waiting := map[string]int{}
	dependents := map[string][]string{}
	for _, n := range tasks {
		for _, e := range g.deps[n] {
			if !in[e.Dep] {
				continue
			}
			waiting[n]++
			dependents[e.Dep] = append(dependents[e.Dep], n)
		}
	}
	var ready []string
	for _, n := range tasks {
		if waiting[n] == 0 {
			ready = append(ready, n)
		}
	}
	index := map[string]int{}
	for i, n := range g.names {
		index[n] = i
	}
	var out []string
	for len(ready) > 0 {
		best := 0
		for i, n := range ready {
			if index[n] < index[ready[best]] {
				best = i
			}
		}
		n := ready[best]
		ready = append(ready[:best], ready[best+1:]...)
		out = append(out, n)
		for _, d := range dependents[n] {
			waiting[d]--
			if waiting[d] == 0 {
				ready = append(ready, d)
			}
		}
	}
	if len(out) != len(tasks) {
		done := map[string]bool{}
		for _, n := range out {
			done[n] = true
		}
		return nil, g.findCycle(tasks, done)
	}
	return out, nil
}

// findCycle walks dependencies among the tasks that were not ordered
// and returns the first cycle it finds.
func (g *Graph) findCycle(tasks []string, done map[string]bool) error {
	const (
		unseen = 0
		active = 1
		closed = 2
	)
	state := map[string]int{}
	var stack []string
	var visit func(n string) []string
	visit = func(n string) []string {
		state[n] = active
		stack = append(stack, n)
		for _, e := range g.deps[n] {
			if done[e.Dep] {
				continue
			}
			if state[e.Dep] == active {
				for i, s := range stack {
					if s == e.Dep {
						cycle := append([]string(nil), stack[i:]...)
						return append(cycle, e.Dep)
					}
				}
			}
			if state[e.Dep] == unseen {
				if c := visit(e.Dep); c != nil {
					return c
				}
			}
		}
		stack = stack[:len(stack)-1]
		state[n] = closed
		return nil
	}
	for _, n := range tasks {
		if !done[n] && state[n] == unseen {
			if c := visit(n); c != nil {
				return &CycleError{Path: c}
			}
		}
	}
	return fmt.Errorf("dependency cycle found but not traced")
}
