package qf

import (
	"fmt"
	"sort"
)

// A Well is the unique local minimum of a positive definite topograph (Δ < 0).
//
// A simple well is a vertex whose three edges all point outward; it is
// determined up to rotation by the cyclic triple of surrounding region values.
// A double well is an edge labeled 0 whose four branching edges all point
// outward; it is determined by the unordered pair of side values {A, B}
// (both end regions carry A+B).
type Well struct {
	Form   Form // a representative form, e.g. (a, h, b) read off at the well
	Double bool
	// Triple holds the region values around the well in cyclic order for a
	// simple well: (a, b, a+b−h). For a double well it holds (a, b, a+b).
	Triple [3]int64
}

// NewWell builds the well read off from a form (a, h, b) with a ≥ h ≥ 0 and
// b ≥ h, i.e. one whose starting edge is the well's minimal edge.
func NewWell(f Form) Well {
	return Well{
		Form:   f,
		Double: f.H == 0,
		Triple: [3]int64{f.A, f.B, f.A + f.B - f.H},
	}
}

// Key returns a canonical identifier of the equivalence class.
//
// Two positive definite topographs are equivalent iff their wells differ by
// rotation and translation, so a simple well is identified by its value
// triple up to cyclic rotation only (mirror images are *distinct* classes),
// and a double well by its unordered side pair.
func (w Well) Key() string {
	if w.Double {
		a, b := w.Triple[0], w.Triple[1]
		if a > b {
			a, b = b, a
		}
		return fmt.Sprintf("D|%d,%d", a, b)
	}
	return "S|" + minimalRotation(w.Triple[:])
}

// Ambiguous reports whether the topograph has reflectional symmetry.
// Double wells always do (reflect across the 0-edge). A simple well is
// reflection-symmetric iff its cyclic triple equals its reversal up to
// rotation, i.e. iff two of the three values coincide.
func (w Well) Ambiguous() bool {
	if w.Double {
		return true
	}
	a, b, c := w.Triple[0], w.Triple[1], w.Triple[2]
	return a == b || b == c || a == c
}

func minimalRotation(vals []int64) string {
	best := ""
	for i := range vals {
		s := ""
		for j := range vals {
			s += fmt.Sprintf("%d,", vals[(i+j)%len(vals)])
		}
		if best == "" || s < best {
			best = s
		}
	}
	return best
}

// EnumerateWells classifies the primitive positive definite forms of
// discriminant Δ < 0. Evaluating Δ = h² − 4ab at a well's minimal edge forces
//
//	ab = (−Δ + h²)/4,   a ≥ h,  b ≥ h,  0 ≤ h ≤ sqrt(−Δ/3),
//
// so candidate wells are read off the divisor lists of (−Δ + h²)/4 for each
// admissible h. Swapping a and b can produce an equivalent well (exactly when
// h = 0, h = a, or h = b); the canonical key deduplicates all such cases.
// The result is sorted principal-class first, then by well values.
func EnumerateWells(D int64) ([]Well, error) {
	if D >= 0 {
		return nil, fmt.Errorf("EnumerateWells needs Δ < 0, got %d", D)
	}
	if Mod(D, 4) > 1 {
		return nil, fmt.Errorf("invalid discriminant %d: must be 0 or 1 mod 4", D)
	}

	var wells []Well
	seen := map[string]bool{}

	hMax := ISqrt(-D / 3)
	for h := int64(0); h <= hMax; h++ {
		if Mod(D-h*h, 4) != 0 { // need h² ≡ Δ (mod 4), i.e. h ≡ Δ (mod 2)
			continue
		}
		product := (-D + h*h) / 4
		for _, a := range Divisors(product) {
			b := product / a
			if a < h || b < h {
				continue
			}
			f := Form{A: a, H: h, B: b}
			if !f.IsPrimitive() {
				continue
			}
			w := NewWell(f)
			if key := w.Key(); !seen[key] {
				seen[key] = true
				wells = append(wells, w)
			}
		}
	}

	sort.Slice(wells, func(i, j int) bool {
		wi, wj := wells[i], wells[j]
		if (wi.Form.A == 1) != (wj.Form.A == 1) {
			return wi.Form.A == 1 // principal class first
		}
		if wi.Form.A != wj.Form.A {
			return wi.Form.A < wj.Form.A
		}
		if wi.Form.H != wj.Form.H {
			return wi.Form.H < wj.Form.H
		}
		return wi.Form.B < wj.Form.B
	})
	return wells, nil
}
