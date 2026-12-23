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
// from deps lists and from inputs that are outputs of another task.
func Build(f *buildfile.File) *Graph {
	g := &Graph{file: f, deps: map[string][]Edge{}}
	for _, t := range f.Tasks {
		g.names = append(g.names, t.Name)
		for _, d := range t.Deps {
			g.deps[t.Name] = append(g.deps[t.Name], Edge{Dep: d.Text})
		}
	}
	g.addImplicitEdges()
	return g
}

// addImplicitEdges makes a task depend on the task that produces one of
// its inputs, unless that dependency is already listed.
func (g *Graph) addImplicitEdges() {
	type output struct{ path, task string }
	var declared []output
	producer := map[string]string{}
	for _, t := range g.file.Tasks {
		for _, o := range t.Outputs {
			file := buildfile.CleanPath(o.Text)
			producer[file] = t.Name
			declared = append(declared, output{file, t.Name})
		}
	}
	for _, t := range g.file.Tasks {
		for _, in := range t.Inputs {
			key := buildfile.CleanPath(in.Text)
			if buildfile.IsInputPattern(key) {
				for _, o := range declared {
					if o.task != t.Name && !g.hasDep(t.Name, o.task) &&
						buildfile.ProfileInputAllows(key, o.path, g.file.ProfileOutputRoot()) &&
						buildfile.MatchInput(key, o.path) {
						g.deps[t.Name] = append(g.deps[t.Name], Edge{Dep: o.task, Input: o.path})
					}
				}
				continue
			}
			p, ok := producer[key]
			if !ok || p == t.Name || g.hasDep(t.Name, p) {
				continue
			}
			g.deps[t.Name] = append(g.deps[t.Name], Edge{Dep: p, Input: key})
		}
	}
}

func (g *Graph) hasDep(task, dep string) bool {
	for _, e := range g.deps[task] {
		if e.Dep == dep {
			return true
		}
	}
	return false
}

// Tasks returns the task names in build file order.
func (g *Graph) Tasks() []string {
	return append([]string(nil), g.names...)
}

// Deps returns the dependencies of a task.
func (g *Graph) Deps(task string) []Edge {
	return append([]Edge(nil), g.deps[task]...)
}
