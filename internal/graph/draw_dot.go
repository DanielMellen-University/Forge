package graph

import (
	"fmt"
	"strings"
	"unicode"
)

// DOT emits Graphviz source with renderer-owned node identifiers. A task
// name can be a DOT keyword without changing the meaning of the drawing.
func (d Drawing) DOT() string {
	var out strings.Builder
	out.WriteString("digraph forge {\n  rankdir=LR;\n")
	for i, node := range d.Nodes {
		fmt.Fprintf(&out, "  n%d [label=%s];\n", i, dotLabel(drawingLabel(node)))
	}
	d.eachRenderedEdge(func(prerequisite, dependent int, inferred bool) {
		fmt.Fprintf(&out, "  n%d -> n%d", prerequisite, dependent)
		if inferred {
			out.WriteString(" [style=dashed, label=\"inferred\"]")
		}
		out.WriteString(";\n")
	})
	out.WriteString("}\n")
	return out.String()
}

func dotLabel(s string) string {
	var out strings.Builder
	out.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			out.WriteByte('\\')
			out.WriteRune(r)
		case !unicode.IsGraphic(r):
			fmt.Fprintf(&out, "U+%04X", r)
		default:
			out.WriteRune(r)
		}
	}
	out.WriteByte('"')
	return out.String()
}

// eachRenderedEdge uses node IDs assigned in drawing order. Only edges
// connecting two present nodes may be emitted by a machine renderer.
func (d Drawing) eachRenderedEdge(emit func(prerequisite, dependent int, inferred bool)) {
	ids := make(map[string]int, len(d.Nodes))
	for i, node := range d.Nodes {
		ids[node.Name] = i
	}
	for dependent, node := range d.Nodes {
		for _, link := range node.Prerequisites {
			if prerequisite, ok := ids[link.Dependency]; ok {
				emit(prerequisite, dependent, link.Inferred)
			}
		}
	}
}
