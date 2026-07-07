package qf

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ASCII drawings of topograph features. A well is drawn as its central
// vertex or 0-edge with the surrounding region values and edge labels. A
// river flows left to right with its positive bank above and negative bank
// below; long rivers show only the first and last few segments and are
// accompanied by a segment table.

// Render draws the well neighborhood.
//
// Simple well (vertex, three outward arrows):
//
//	            ^
//	2           |  2        3
//	            |
//	            o
//	     2 /     \ 4
//	      v         v
//	            3
//
// Double well (0-edge; side regions above and below, both end regions
// carry a+b, branch edges labeled 2a and 2b):
//
//	            1
//	    \ 2           2 /
//	6   o———————0———————o   6
//	    / 10         10 \
//	            5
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
	sb.WriteString("                  ^\n")
	sb.WriteString(fmt.Sprintf("    %s        |  %s      %s\n", centerInt(a, 6), fmtLabel(h), centerInt(b, 6)))
	sb.WriteString("                  |\n")
	sb.WriteString("                  o\n")
	sb.WriteString(fmt.Sprintf("           %s /     \\ %s\n", fmtLabel(ha), fmtLabel(hb)))
	sb.WriteString("            v         v\n")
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

// riverShownSegments is how many segments are drawn (and tabulated) at each
// end of a river; the middle of longer periods is elided.
const riverShownSegments = 3

// Render draws one period of the river as a three-band diagram plus a
// segment table. Each segment contributes an edge —(h)— to the river line;
// region boundaries (|) appear on a bank where the river turns toward it,
// and each bank value is printed once, centered in its span:
//
//	+bank      1     |  4      ···     4    |     1
//	river  >—(0)——(2)——(4)  ···  (-4)——(-2)—> (repeats)
//	-bank    -5   |  -4      ···       -1
func (c RiverCycle) Render() string {
	k := len(c.Segments)
	ranges := [][2]int{{0, k}}
	if k > 2*riverShownSegments {
		ranges = [][2]int{{0, riverShownSegments}, {k - riverShownSegments, k}}
	}
	top, mid, bot := c.riverRows(ranges)

	var sb strings.Builder
	sb.WriteString(" +bank " + strings.TrimRight(top, " ") + "\n")
	sb.WriteString(" river " + mid + "\n")
	sb.WriteString(" -bank " + strings.TrimRight(bot, " ") + "\n\n")
	sb.WriteString(c.segmentTable())
	sb.WriteString(fmt.Sprintf("\n  period: %d\n", k))
	return sb.String()
}

// riverRows assembles the three display rows over the given segment index
// ranges, eliding the stretch between consecutive ranges.
func (c RiverCycle) riverRows(ranges [][2]int) (top, mid, bot string) {
	// turnsUp[i]: after segment i the river turns toward the positive bank
	// (the value at the downstream end of edge i is positive).
	turnsUp := make([]bool, len(c.Segments))
	for i, s := range c.Segments {
		turnsUp[i] = s.A+s.B+s.H > 0
	}

	const gap = "  ···  "
	blank := strings.Repeat(" ", utf8.RuneCountInString(gap))

	var topB, midB, botB strings.Builder
	topB.WriteString("  ")
	midB.WriteString(" >")
	botB.WriteString("  ")
	for i, r := range ranges {
		if i > 0 {
			topB.WriteString(blank)
			midB.WriteString(gap)
			botB.WriteString(blank)
		}
		t, m, b := c.bandRows(r[0], r[1], turnsUp)
		topB.WriteString(t)
		midB.WriteString(m)
		botB.WriteString(b)
	}
	midB.WriteString("> (repeats)")
	return topB.String(), midB.String(), botB.String()
}

// bandRows renders segments [from, to) as aligned top/river/bottom rows.
func (c RiverCycle) bandRows(from, to int, turnsUp []bool) (top, mid, bot string) {
	cells := make([]string, to-from)
	starts := make([]int, to-from+1)
	width := 0
	for i := range cells {
		cell := fmt.Sprintf("—(%d)—", c.Segments[from+i].H)
		for utf8.RuneCountInString(cell) < 8 {
			cell = "—" + cell + "—"
		}
		cells[i] = cell
		starts[i] = width
		width += utf8.RuneCountInString(cell)
	}
	starts[len(cells)] = width

	bank := func(isTop bool) string {
		line := []rune(strings.Repeat(" ", width))
		spanFirst := from
		for i := from; i < to; i++ {
			boundary := turnsUp[i] == isTop
			if !boundary && i < to-1 {
				continue
			}
			var v int64
			if isTop {
				v = c.Segments[spanFirst].A
			} else {
				v = c.Segments[spanFirst].B
			}
			label := []rune(fmt.Sprintf("%d", v))
			lo, hi := starts[spanFirst-from], starts[i-from+1]
			at := (lo + hi - len(label)) / 2
			for j, r := range label {
				if p := at + j; p >= 0 && p < len(line) {
					line[p] = r
				}
			}
			if boundary && i < to-1 {
				line[starts[i-from+1]] = '|'
			}
			spanFirst = i + 1
		}
		return string(line)
	}
	return bank(true), strings.Join(cells, ""), bank(false)
}

// segmentTable lists the (a, h, b) triples of the period, elided like the
// drawing when the period is long.
func (c RiverCycle) segmentTable() string {
	k := len(c.Segments)
	var sb strings.Builder
	sb.WriteString("  segments of one period:\n")
	sb.WriteString(fmt.Sprintf("    %4s %7s %7s %7s\n", "#", "a", "h", "b"))
	row := func(i int) {
		s := c.Segments[i]
		sb.WriteString(fmt.Sprintf("    %4d %7d %7d %7d\n", i+1, s.A, s.H, s.B))
	}
	if k <= 2*riverShownSegments {
		for i := 0; i < k; i++ {
			row(i)
		}
	} else {
		for i := 0; i < riverShownSegments; i++ {
			row(i)
		}
		sb.WriteString(fmt.Sprintf("    %4s %7s %7s %7s\n", "⋮", "⋮", "⋮", "⋮"))
		for i := k - riverShownSegments; i < k; i++ {
			row(i)
		}
	}
	return sb.String()
}
