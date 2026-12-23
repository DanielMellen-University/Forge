package graph

import (
	"fmt"
	"strings"
)

// Text describes each task and its prerequisites on separate lines.
func (d Drawing) Text() string {
	if len(d.Nodes) == 0 {
		return "No tasks.\n"
	}
	var out strings.Builder
	for _, node := range d.Nodes {
		fmt.Fprintln(&out, node.Name)
		if len(node.Prerequisites) == 0 {
			fmt.Fprintln(&out, "  (no prerequisites)")
			continue
		}
		for _, edge := range node.Prerequisites {
			fmt.Fprintf(&out, "  depends on %s\n", edge.Dependency)
		}
	}
	return out.String()
}
