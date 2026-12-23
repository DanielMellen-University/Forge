package graph

import (
	"slices"
	"strings"
)

// DrawingNode is the presentation view of a task. It carries neither task
// configuration nor command data.
type DrawingNode struct {
	Name          string
	Default       bool
	Prerequisites []DrawingLink
}

// DrawingLink identifies a prerequisite without exposing its file path.
type DrawingLink struct {
	Dependency string
	Inferred   bool
}

// Drawing is the safe, sorted view of a dependency graph.
type Drawing struct {
	Nodes []DrawingNode
}

// Draw validates the whole graph before projecting nodes in name order.
// It uses Order for cycle diagnostics, not the display's sorted order.
func (g *Graph) Draw() (Drawing, error) {
	order, err := g.Order()
	if err != nil {
		return Drawing{}, err
	}
	return g.draw(order), nil
}

func (g *Graph) draw(names []string) Drawing {
	slices.Sort(names)
	var result Drawing
	for _, name := range names {
		node := DrawingNode{
			Name:    name,
			Default: g.file.Default != nil && g.file.Default.Text == name,
		}
		edges := g.Deps(name)
		slices.SortFunc(edges, func(a, b Edge) int { return strings.Compare(a.Dep, b.Dep) })
		for _, e := range edges {
			node.Prerequisites = append(node.Prerequisites, DrawingLink{
				Dependency: e.Dep, Inferred: e.Input != "",
			})
		}
		result.Nodes = append(result.Nodes, node)
	}
	return result
}
