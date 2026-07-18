package qf

import (
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestRenderWell(t *testing.T) {
	wells, _ := EnumerateWells(-20)
	for _, w := range wells {
		out := w.Render()
		if w.Double {
			for _, want := range []string{"0", "1", "5", "6", "double well"} {
				if !strings.Contains(out, want) {
					t.Errorf("double well render missing %q:\n%s", want, out)
				}
			}
		} else {
			// Simple well (2,2,3): values 2, 3, 3 around the vertex.
			for _, want := range []string{"2", "3", "simple well", "(2, 3, 3)"} {
				if !strings.Contains(out, want) {
					t.Errorf("simple well render missing %q:\n%s", want, out)
				}
			}
		}
	}
}

// A short river (period ≤ 6) is drawn and tabulated in full.
func TestRenderRiverShort(t *testing.T) {
	cycle := Follow(Segment{1, 0, -2}) // Δ = 8, period 4
	out := cycle.Render()
	for _, want := range []string{"+bank", "river", "-bank", "period: 4", "-2", "(repeats)", "segments of one period"} {
		if !strings.Contains(out, want) {
			t.Errorf("river render missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "···") || strings.Contains(out, "⋮") {
		t.Errorf("short river should not be elided:\n%s", out)
	}
	for _, s := range cycle.Segments {
		if !strings.Contains(out, "("+strconv.FormatInt(s.H, 10)+")") {
			t.Errorf("river render missing edge label %d:\n%s", s.H, out)
		}
	}
}

// A long river shows 3 segments from each end, elides the middle, and the
// table does the same.
func TestRenderRiverTruncated(t *testing.T) {
	cycle := Follow(Segment{1, 0, -5}) // Δ = 20, period 8
	out := cycle.Render()
	if !strings.Contains(out, "···") || !strings.Contains(out, "⋮") {
		t.Fatalf("long river should be elided:\n%s", out)
	}
	// First three and last three edge labels must appear on the river line.
	riverLine := ""
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, " river ") {
			riverLine = line
		}
	}
	k := len(cycle.Segments)
	for _, i := range []int{0, 1, 2, k - 3, k - 2, k - 1} {
		label := "(" + strconv.FormatInt(cycle.Segments[i].H, 10) + ")"
		if !strings.Contains(riverLine, label) {
			t.Errorf("river line missing edge label %s:\n%s", label, out)
		}
	}
	// The table lists exactly 3 + 3 segment rows around an ellipsis row.
	tableRows := 0
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 4 {
			if _, err := strconv.Atoi(fields[0]); err == nil {
				tableRows++
			}
		}
	}
	if tableRows != 6 {
		t.Errorf("table has %d segment rows, want 6:\n%s", tableRows, out)
	}
}

// The three band rows must stay column-aligned (same rune width) even though
// the river line uses multi-byte runes.
func TestRenderRiverAlignment(t *testing.T) {
	for _, start := range []Segment{{1, 0, -2}, {1, 0, -5}, {1, 0, -13}} {
		cycle := Follow(start)
		ranges := [][2]int{{0, len(cycle.Segments)}}
		if len(cycle.Segments) > 2*riverShownSegments {
			ranges = [][2]int{{0, riverShownSegments}, {len(cycle.Segments) - riverShownSegments, len(cycle.Segments)}}
		}
		top, mid, bot := cycle.riverRows(ranges)
		wTop, wBot := utf8.RuneCountInString(top), utf8.RuneCountInString(bot)
		wMid := utf8.RuneCountInString(strings.TrimSuffix(mid, "> (repeats)"))
		if wTop != wBot || wTop != wMid {
			t.Errorf("rows misaligned for %v: top=%d mid=%d bot=%d", start, wTop, wMid, wBot)
		}
	}
}
