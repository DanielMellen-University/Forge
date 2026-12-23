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
