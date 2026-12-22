// Package graph builds the task dependency graph of a build file and
// orders tasks so every task runs after the tasks it depends on.
package graph

import "github.com/DanielMellen-University/Forge/internal/buildfile"

// Graph holds the tasks of a build file and their dependencies.
type Graph struct {
	file  *buildfile.File
	names []string
	// deps maps a task to the tasks it depends on, each with the reason.
	deps map[string][]Edge
}

// Edge is one dependency of a task.
type Edge struct {
	Dep string
	// Input is the file that created an implicit dependency, or "" for
	// a dependency written in deps.
	Input string
}

// Build creates the graph for a validated build file. Dependencies come
// from deps lists.
func Build(f *buildfile.File) *Graph {
	g := &Graph{file: f, deps: map[string][]Edge{}}
	for _, t := range f.Tasks {
		g.names = append(g.names, t.Name)
		for _, d := range t.Deps {
			g.deps[t.Name] = append(g.deps[t.Name], Edge{Dep: d.Text})
		}
	}
	return g
}

// Tasks returns the task names in build file order.
func (g *Graph) Tasks() []string {
	return append([]string(nil), g.names...)
}

// Deps returns the dependencies of a task.
func (g *Graph) Deps(task string) []Edge {
	return append([]Edge(nil), g.deps[task]...)
}
