package graph

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

func drawingLabel(node DrawingNode) string {
	switch {
	case node.Default && node.Target:
		return node.Name + " (default, target)"
	case node.Default:
		return node.Name + " (default)"
	case node.Target:
		return node.Name + " (target)"
	default:
		return node.Name
	}
}

// Text does not emit terminal controls, even for an externally composed Drawing.
func textLabel(s string) string {
	for _, r := range s {
		if !unicode.IsGraphic(r) {
			return strconv.QuoteToGraphic(s)
		}
	}
	return s
}

// Text describes each task and its prerequisites on separate lines.
func (d Drawing) Text() string {
	if len(d.Nodes) == 0 {
		return "No tasks.\n"
	}
	var out strings.Builder
	for _, node := range d.Nodes {
		fmt.Fprintln(&out, textLabel(drawingLabel(node)))
		if len(node.Prerequisites) == 0 {
			fmt.Fprintln(&out, "  (no prerequisites)")
			continue
		}
		for _, edge := range node.Prerequisites {
			label := textLabel(edge.Dependency)
			if edge.Inferred {
				fmt.Fprintf(&out, "  depends on %s (inferred)\n", label)
			} else {
				fmt.Fprintf(&out, "  depends on %s\n", label)
			}
		}
	}
	return out.String()
}
