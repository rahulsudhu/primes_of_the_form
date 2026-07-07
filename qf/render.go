package qf

import (
	"fmt"
	"strings"
)

// ASCII renderings of the two topograph features, in the spirit of the
// paper's figures. All arrows point away from a well; a river flows left to
// right with its positive bank above and negative bank below.

// Render draws the well neighborhood.
//
// Simple well (vertex, three outward edges):
//
//	2         |         3
//	          | 2
//	          o
//	    2 /     \ 4
//	    /    3    \
//
// Double well (0-edge, side regions left/right of it, end regions above and
// below carry a+b):
//
//	    \    6    /
//	 2   \       /   10
//	      o--0--o
//	2    /       \   10
//	    /    6    \
func (w Well) Render() string {
	if w.Double {
		a, b, s := w.Triple[0], w.Triple[1], w.Triple[2]
		la, lb := fmtLabel(2*a), fmtLabel(2*b)
		edge := "o———————0———————o"
		width := len([]rune(edge))
		sEnd := fmt.Sprintf("%d", s)
		pad := strings.Repeat(" ", len(sEnd)+3)
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("%s%s\n", pad, centerInt(a, width)))
		sb.WriteString(fmt.Sprintf("%s\\ %s %s %s /\n", pad, la, strings.Repeat(" ", width-len(la)-len(la)-6), la))
		sb.WriteString(fmt.Sprintf("%s   %s   %s\n", sEnd, edge, sEnd))
		sb.WriteString(fmt.Sprintf("%s/ %s %s %s \\\n", pad, lb, strings.Repeat(" ", width-len(lb)-len(lb)-6), lb))
		sb.WriteString(fmt.Sprintf("%s%s\n", pad, centerInt(b, width)))
		sb.WriteString(fmt.Sprintf("\n  double well: 0-edge between %d and %d, end regions %d; all arrows outward\n", a, b, s))
		return sb.String()
	}

	a, b, c := w.Triple[0], w.Triple[1], w.Triple[2]
	h := w.Form.H
	ha, hb := 2*w.Form.A-h, 2*w.Form.B-h
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("                  ^\n"))
	sb.WriteString(fmt.Sprintf("    %s        |  %s      %s\n", centerInt(a, 6), fmtLabel(h), centerInt(b, 6)))
	sb.WriteString(fmt.Sprintf("                  |\n"))
	sb.WriteString(fmt.Sprintf("                  o\n"))
	sb.WriteString(fmt.Sprintf("           %s /     \\ %s\n", fmtLabel(ha), fmtLabel(hb)))
	sb.WriteString(fmt.Sprintf("            v         v\n"))
	sb.WriteString(fmt.Sprintf("               %s\n", centerInt(c, 7)))
	sb.WriteString(fmt.Sprintf("\n  simple well: values (%d, %d, %d) around the vertex; all arrows outward\n", a, b, c))
	return sb.String()
}

func centerInt(n int64, width int) string {
	s := fmt.Sprintf("%d", n)
	if len(s) >= width {
		return s
	}
	left := (width - len(s)) / 2
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", width-len(s)-left)
}

func fmtLabel(h int64) string { return fmt.Sprintf("%d", h) }

// Render draws one period of the river as a three-band diagram: the positive
// bank, the river edges with their labels h (flow is left to right), and the
// negative bank. Region boundaries appear where the river turns; a region
// value is printed once, centered in its span.
//
//	+bank |      1       |  4  |  5  |  4  |      1 ...
//	river >—(0)—(2)—(4)——(2)—(0)—(-2)——(-4)—(-2)—> (repeats)
//	-bank |  -5  |  -4  |         -1          |  -4 ...
func (c RiverCycle) Render() string {
	k := len(c.Segments)
	cells := make([]string, k)
	for i, s := range c.Segments {
		cells[i] = fmt.Sprintf("—(%d)—", s.H)
	}

	// Boundaries: after segment i the river turns positive (top boundary)
	// if d = a+b+h > 0, else negative (bottom boundary).
	turnTop := make([]bool, k) // boundary between segment i and i+1 on top bank
	for i, s := range c.Segments {
		turnTop[i] = s.A+s.B+s.H > 0
	}

	// Build the river line and record the horizontal extent of each cell.
	var river strings.Builder
	river.WriteString(" >")
	starts := make([]int, k+1)
	for i, cell := range cells {
		starts[i] = river.Len()
		river.WriteString(cell)
	}
	starts[k] = river.Len()
	river.WriteString("> (repeats)")

	// Bank rows: a bank region spans consecutive segments until the river
	// turns toward that bank; print '|' at boundaries and the region value
	// once, centered in its span.
	bank := func(top bool) string {
		line := make([]rune, starts[k]+1)
		for i := range line {
			line[i] = ' '
		}
		spanFirst := 0
		for i := 0; i < k; i++ {
			boundary := turnTop[i] == top
			if !boundary && i < k-1 {
				continue
			}
			// Span covers segments spanFirst..i.
			var v int64
			if top {
				v = c.Segments[spanFirst].A
			} else {
				v = c.Segments[spanFirst].B
			}
			label := []rune(fmt.Sprintf("%d", v))
			from, to := starts[spanFirst], starts[i+1]
			mid := (from + to - len(label)) / 2
			for j, r := range label {
				if mid+j >= 0 && mid+j < len(line) {
					line[mid+j] = r
				}
			}
			if boundary {
				line[starts[i+1]] = '|'
			}
			spanFirst = i + 1
		}
		return string(line)
	}

	var sb strings.Builder
	sb.WriteString(" +bank " + bank(true) + "\n")
	sb.WriteString(" river " + river.String() + "\n")
	sb.WriteString(" -bank " + bank(false) + "\n")
	sb.WriteString(fmt.Sprintf("\n  period %d; flow →; the river separates the positive bank from the negative bank\n", k))
	return sb.String()
}
