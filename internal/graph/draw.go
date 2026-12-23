package graph

import "slices"

// DrawingNode is the presentation view of a task. It carries neither task
// configuration nor command data.
type DrawingNode struct {
	Name    string
	Default bool
}

// Drawing is the safe, sorted view of a dependency graph.
type Drawing struct {
	Nodes []DrawingNode
}

// Draw projects tasks in name order without modifying the original graph.
func (g *Graph) Draw() Drawing {
	names := g.Tasks()
	slices.Sort(names)
	var result Drawing
	for _, name := range names {
		result.Nodes = append(result.Nodes, DrawingNode{
			Name:    name,
			Default: g.file.Default != nil && g.file.Default.Text == name,
		})
	}
	return result
}
