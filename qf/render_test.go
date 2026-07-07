package qf

import (
	"strconv"
	"strings"
	"testing"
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
			// Simple well (2,2,3): values 2, 3, 3 and edge labels 2, 2, 4.
			for _, want := range []string{"2", "3", "simple well", "(2, 3, 3)"} {
				if !strings.Contains(out, want) {
					t.Errorf("simple well render missing %q:\n%s", want, out)
				}
			}
		}
	}
}

func TestRenderRiver(t *testing.T) {
	cycle := Follow(Segment{1, 0, -5})
	out := cycle.Render()
	for _, want := range []string{"+bank", "river", "-bank", "period 8", "-5", "(repeats)"} {
		if !strings.Contains(out, want) {
			t.Errorf("river render missing %q:\n%s", want, out)
		}
	}
	// Every edge label of the period must appear.
	for _, s := range cycle.Segments {
		if !strings.Contains(out, "("+strconv.FormatInt(s.H, 10)+")") {
			t.Errorf("river render missing edge label %d:\n%s", s.H, out)
		}
	}
}
