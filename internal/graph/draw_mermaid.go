package graph

import (
	"fmt"
	"strings"
	"unicode"
)

// Mermaid emits Mermaid flowchart source, never HTML labels or directives.
func (d Drawing) Mermaid() string {
	var out strings.Builder
	out.WriteString("flowchart LR\n")
	for i, node := range d.Nodes {
		fmt.Fprintf(&out, "  n%d[\"%s\"]\n", i, mermaidLabel(drawingLabel(node)))
	}
	d.eachRenderedEdge(func(prerequisite, dependent int, inferred bool) {
		if inferred {
			fmt.Fprintf(&out, "  n%d -. inferred .-> n%d\n", prerequisite, dependent)
		} else {
			fmt.Fprintf(&out, "  n%d --> n%d\n", prerequisite, dependent)
		}
	})
	return out.String()
}

// Mermaid accepts decimal entities when a label contains syntax characters.
func mermaidLabel(s string) string {
	var out strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune(" .-_(),", r) {
			out.WriteRune(r)
		} else if unicode.IsGraphic(r) {
			fmt.Fprintf(&out, "#%d;", r)
		} else {
			fmt.Fprintf(&out, "U+%04X", r)
		}
	}
	return out.String()
}
