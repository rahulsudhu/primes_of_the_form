package qf

import (
	"fmt"
	"sort"
	"strings"
)

// A Segment is one edge of a river, oriented downstream: the region on one
// side has positive value A, the other negative value B, and the edge label
// (in the downstream direction) is H. Evaluating Δ = H² − 4AB across a river
// edge forces
//
//	A·(−B) = (Δ − H²)/4,   A > 0,  B < 0,  |H| < sqrt(Δ),
//
// so a given discriminant admits only finitely many segments — which is why
// every river is periodic.
type Segment struct {
	A int64 `json:"a"`
	H int64 `json:"h"`
	B int64 `json:"b"`
}

// Form converts the segment to its quadratic form.
func (s Segment) Form() Form { return Form{A: s.A, H: s.H, B: s.B} }

func (s Segment) key() string { return fmt.Sprintf("%d,%d,%d", s.A, s.H, s.B) }

// Next flows one step downstream. At the downstream end of the current edge
// sits the region with value d = A + B + H (arithmetic progression rule).
// The river continues along whichever new edge still separates a positive
// region from a negative one:
//
//	d < 0: river turns to keep A on the positive side; new edge (A, A+d−B, d)
//	d > 0: river turns to keep B on the negative side; new edge (d, d+B−A, B)
//
// d = 0 cannot occur when Δ is not a perfect square (that would be a lake).
func (s Segment) Next() Segment {
	d := s.A + s.B + s.H
	if d == 0 {
		panic("river reached a lake: square discriminant")
	}
	if d < 0 {
		return Segment{A: s.A, H: s.A + d - s.B, B: d}
	}
	return Segment{A: d, H: d + s.B - s.A, B: s.B}
}

// A RiverCycle is one period of a periodic river: the finitely many segments
// visited before the sequence repeats. Each cycle is one equivalence class
// of indefinite forms, since the river is the unique invariant feature of an
// indefinite topograph.
type RiverCycle struct {
	Segments []Segment
}

// Follow traverses the river downstream from start until the start segment
// recurs. The step map is invertible, so the orbit is purely periodic and the
// first repeat is the start itself.
func Follow(start Segment) RiverCycle {
	segments := []Segment{start}
	for cur := start.Next(); cur != start; cur = cur.Next() {
		segments = append(segments, cur)
	}
	return RiverCycle{Segments: segments}
}

// Key returns a canonical identifier: the lexicographically minimal rotation
// of the segment sequence. Orientation is NOT quotiented out — a cycle and its
// mirror are distinct classes unless the topograph is reflection-symmetric.
func (c RiverCycle) Key() string {
	keys := make([]string, len(c.Segments))
	for i, s := range c.Segments {
		keys[i] = s.key()
	}
	best := ""
	for i := range keys {
		var b strings.Builder
		for j := range keys {
			b.WriteString(keys[(i+j)%len(keys)])
			b.WriteByte(';')
		}
		if s := b.String(); best == "" || s < best {
			best = s
		}
	}
	return best
}

// Ambiguous reports whether the topograph has reflectional symmetry:
// the river of the mirror form must be the same cycle.
func (c RiverCycle) Ambiguous() bool {
	s := c.Segments[0]
	mirror := Segment{A: s.A, H: -s.H, B: s.B}
	return Follow(mirror).Key() == c.Key()
}

// Representative picks a stable representative form: prefer a segment with
// A = 1 and minimal |H| (so the principal cycle reports x² + By²), otherwise
// the lexicographically smallest (A, H, B).
func (c RiverCycle) Representative() Form {
	best := c.Segments[0]
	for _, s := range c.Segments[1:] {
		if segmentLess(s, best) {
			best = s
		}
	}
	return best.Form()
}

func segmentLess(a, b Segment) bool {
	absH := func(h int64) int64 {
		if h < 0 {
			return -h
		}
		return h
	}
	if absH(a.H) != absH(b.H) {
		return absH(a.H) < absH(b.H) // minimal |h| keeps diagonal reps like 8x²−y²
	}
	if a.A != b.A {
		return a.A < b.A
	}
	if a.H != b.H {
		return a.H > b.H // prefer +h over −h
	}
	return a.B > b.B // prefer smaller |B|
}

// EnumerateRiverSegments lists every primitive oriented river segment of
// non-square discriminant Δ > 0, from the divisor lists of (Δ − h²)/4 for
// each admissible h.
func EnumerateRiverSegments(D int64) ([]Segment, error) {
	if D <= 0 {
		return nil, fmt.Errorf("EnumerateRiverSegments needs Δ > 0, got %d", D)
	}
	if Mod(D, 4) > 1 {
		return nil, fmt.Errorf("invalid discriminant %d: must be 0 or 1 mod 4", D)
	}
	if _, square := SquareRoot(D); square {
		return nil, fmt.Errorf("square discriminant %d: topograph has lakes, not a periodic river", D)
	}

	var segments []Segment
	hMax := ISqrt(D)
	for h := -hMax; h <= hMax; h++ {
		if Mod(D-h*h, 4) != 0 {
			continue
		}
		product := (D - h*h) / 4 // = a·(−b) > 0
		for _, a := range Divisors(product) {
			s := Segment{A: a, H: h, B: -product / a}
			if s.Form().IsPrimitive() {
				segments = append(segments, s)
			}
		}
	}
	return segments, nil
}

// RiverCycles classifies the primitive indefinite forms of non-square Δ > 0:
// every primitive segment lies on exactly one periodic river, and each river
// is one equivalence class. Cycles are sorted principal-class first.
func RiverCycles(D int64) ([]RiverCycle, error) {
	segments, err := EnumerateRiverSegments(D)
	if err != nil {
		return nil, err
	}

	visited := make(map[Segment]bool, len(segments))
	var cycles []RiverCycle
	for _, s := range segments {
		if visited[s] {
			continue
		}
		cycle := Follow(s)
		for _, seg := range cycle.Segments {
			visited[seg] = true
		}
		cycles = append(cycles, cycle)
	}

	sort.Slice(cycles, func(i, j int) bool {
		ri, rj := cycles[i].Representative(), cycles[j].Representative()
		if (ri.A == 1) != (rj.A == 1) {
			return ri.A == 1
		}
		if ri.A != rj.A {
			return ri.A < rj.A
		}
		if ri.H != rj.H {
			return ri.H < rj.H
		}
		return ri.B > rj.B
	})
	return cycles, nil
}
