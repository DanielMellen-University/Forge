package graph

// Needed returns target and every task it depends on, directly or
// indirectly, in run order. A cycle among those tasks returns a
// *CycleError.
func (g *Graph) Needed(target string) ([]string, error) {
	seen := map[string]bool{}
	var visit func(n string)
	visit = func(n string) {
		if seen[n] {
			return
		}
		seen[n] = true
		for _, e := range g.deps[n] {
			visit(e.Dep)
		}
	}
	visit(target)
	var tasks []string
	for _, n := range g.names {
		if seen[n] {
			tasks = append(tasks, n)
		}
	}
	return g.order(tasks)
}
