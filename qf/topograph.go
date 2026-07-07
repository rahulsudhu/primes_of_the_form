package qf

import (
	"fmt"
	"math/big"
)

// This file implements Algorithm 39 step 4: "Search the topograph of f".
//
// Values on a topograph strictly increase as you walk away from the well
// (Δ < 0) or away from the river on the positive side (Δ > 0) — the climbing
// lemma. So all regions with value ≤ bound form a finite, connected band
// around the well/river, and a pruned tree walk enumerates them completely.
// This gives an exact membership test "is t represented by f?" for any
// 0 < t ≤ bound, together with a witness vector.

// Vec is a lax vector ±(x, y). Coordinates use big.Int because river periods
// can involve vectors as large as fundamental Pell solutions.
type Vec struct {
	X, Y *big.Int
}

func vec(x, y int64) Vec { return Vec{big.NewInt(x), big.NewInt(y)} }

func (v Vec) add(w Vec) Vec {
	return Vec{new(big.Int).Add(v.X, w.X), new(big.Int).Add(v.Y, w.Y)}
}

func (v Vec) sub(w Vec) Vec {
	return Vec{new(big.Int).Sub(v.X, w.X), new(big.Int).Sub(v.Y, w.Y)}
}

func (v Vec) neg() Vec {
	return Vec{new(big.Int).Neg(v.X), new(big.Int).Neg(v.Y)}
}

// normalize picks the canonical representative of the lax vector ±v:
// y > 0, or y = 0 and x > 0.
func (v Vec) normalize() Vec {
	switch v.Y.Sign() {
	case -1:
		return v.neg()
	case 0:
		if v.X.Sign() < 0 {
			return v.neg()
		}
	}
	return v
}

func (v Vec) key() string { return v.X.String() + "," + v.Y.String() }

func (v Vec) String() string { return fmt.Sprintf("(%s, %s)", v.X, v.Y) }

// eval computes f(v) exactly.
func (f Form) evalVec(v Vec) *big.Int {
	xx := new(big.Int).Mul(v.X, v.X)
	xy := new(big.Int).Mul(v.X, v.Y)
	yy := new(big.Int).Mul(v.Y, v.Y)
	out := new(big.Int).Mul(big.NewInt(f.A), xx)
	out.Add(out, new(big.Int).Mul(big.NewInt(f.H), xy))
	out.Add(out, new(big.Int).Mul(big.NewInt(f.B), yy))
	return out
}

func (f Form) evalVecInt(v Vec) (int64, bool) {
	val := f.evalVec(v)
	if !val.IsInt64() {
		return 0, false
	}
	return val.Int64(), true
}

// crossing represents "we stand on the edge between regions u and w, having
// arrived from the end-region prev; the far end is the region to explore".
type crossing struct {
	u, w, prev Vec
}

// farRegion resolves the region across the edge: the ends of the edge between
// regions u and w are u+w and u−w, and prev is one of them.
func (c crossing) farRegion() Vec {
	sum := c.u.add(c.w).normalize()
	if sum.key() == c.prev.normalize().key() {
		return c.u.sub(c.w).normalize()
	}
	return sum
}

// ValuesUpTo enumerates every positive value v ≤ bound on the topograph of
// the primitive form f (with a witness lax vector for each), by walking the
// finite band of small-value regions:
//
//   - Δ < 0: descend to the well, then flood outward pruning values > bound.
//   - Δ > 0 (non-square): traverse one river period; the positive-side bank
//     regions seed an outward flood on the positive side only.
//
// The climbing lemma guarantees the prune is exact: beyond a region whose
// value exceeds bound, every value is even larger.
func (f Form) ValuesUpTo(bound int64) (map[int64]Vec, error) {
	D := f.Discriminant()
	if D == 0 {
		return nil, fmt.Errorf("degenerate form %s", f)
	}
	if _, square := SquareRoot(D); square {
		return nil, fmt.Errorf("square discriminant %d: topograph has lakes", D)
	}

	// Work with a positive definite / positive-representing orientation.
	if D < 0 && f.A < 0 {
		return nil, fmt.Errorf("negative definite form %s never represents positive values", f)
	}

	found := map[int64]Vec{}
	record := func(v Vec) (int64, bool) {
		val, ok := f.evalVecInt(v)
		if !ok || val <= 0 || val > bound {
			if !ok {
				return 0, false
			}
			return val, false
		}
		if _, dup := found[val]; !dup {
			found[val] = v
		}
		return val, true
	}

	var frontier []crossing
	if D < 0 {
		frontier = f.wellSeeds(record)
	} else {
		var err error
		frontier, err = f.riverSeeds(record)
		if err != nil {
			return nil, err
		}
	}

	// Flood outward. Each crossing yields the far region; if its value is
	// within bound, recurse across the two new edges bordering it.
	for len(frontier) > 0 {
		c := frontier[len(frontier)-1]
		frontier = frontier[:len(frontier)-1]
		far := c.farRegion()
		val, ok := f.evalVecInt(far)
		if !ok || val > bound {
			continue // climbing lemma: everything beyond is larger
		}
		if val <= 0 {
			continue // river's negative side; never explored further
		}
		record(far)
		frontier = append(frontier,
			crossing{u: c.u, w: far, prev: c.w},
			crossing{u: c.w, w: far, prev: c.u},
		)
	}
	return found, nil
}

// wellSeeds locates the well of a positive definite form by Lagrange
// reduction (repeatedly shorten the longer of two lax vectors by the other
// until f(u), f(w) are the two successive minima), records the three well
// regions, and seeds the outward flood.
func (f Form) wellSeeds(record func(Vec) (int64, bool)) []crossing {
	u, w := vec(1, 0), vec(0, 1)
	value := func(v Vec) *big.Int { return f.evalVec(v) }

	for {
		if value(u).Cmp(value(w)) > 0 {
			u, w = w, u
		}
		// Try to improve w by ±u.
		sum, diff := u.add(w).normalize(), u.sub(w).normalize()
		better := sum
		if value(diff).Cmp(value(sum)) < 0 {
			better = diff
		}
		if value(better).Cmp(value(w)) >= 0 {
			break
		}
		w = better
	}

	// The well vertex is {u, w, s} where s is the smaller of u±w — there the
	// minimal edge label h = |f(u)+f(w)−f(s)| satisfies h ≤ 2f(u)−h etc.,
	// i.e. all arrows point outward.
	sum, diff := u.add(w).normalize(), u.sub(w).normalize()
	s := sum
	if value(diff).Cmp(value(sum)) < 0 {
		s = diff
	}

	record(u)
	record(w)
	record(s)
	return []crossing{
		{u: u, w: w, prev: s},
		{u: u, w: s, prev: w},
		{u: w, w: s, prev: u},
	}
}

// riverSeeds walks one full period of the river of an indefinite form,
// recording positive bank values, and returns crossings that seed the
// outward flood on the positive side.
//
// State: the river edge separates region pu (value > 0) from region nv
// (value < 0); "up" is the region at the upstream end of the edge. At the
// downstream end sits region d (one of pu±nv); if f(d) < 0 the river turns
// keeping pu, if f(d) > 0 it turns keeping nv, and in the latter case the
// two positive regions pu, d are adjacent — their shared edge (whose river-
// side end is nv) seeds the flood.
func (f Form) riverSeeds(record func(Vec) (int64, bool)) ([]crossing, error) {
	pu, nv, err := f.findRiverEdge()
	if err != nil {
		return nil, err
	}
	up := pu.sub(nv).normalize() // pick one end as upstream; flow is then fixed

	type segState struct{ a, h, b int64 }
	segOf := func(pu, nv, up Vec) (segState, error) {
		a, ok1 := f.evalVecInt(pu)
		b, ok2 := f.evalVecInt(nv)
		e, ok3 := f.evalVecInt(up)
		if !ok1 || !ok2 || !ok3 {
			return segState{}, fmt.Errorf("river walk overflowed int64 on %s", f)
		}
		return segState{a: a, h: a + b - e, b: b}, nil // upstream end = a+b−h
	}

	start, err := segOf(pu, nv, up)
	if err != nil {
		return nil, err
	}
	record(pu)

	var seeds []crossing
	for {
		// Downstream end of the current edge.
		down := pu.add(nv).normalize()
		if down.key() == up.key() {
			down = pu.sub(nv).normalize()
		}
		dval := f.evalVec(down)
		if dval.Sign() == 0 {
			return nil, fmt.Errorf("river reached a lake for %s", f)
		}
		if dval.Sign() > 0 {
			// River turns: new positive region `down` adjacent to pu.
			// Their shared edge has the current vertex (region nv) at its
			// river-side end — the flood explores its far end.
			seeds = append(seeds, crossing{u: pu, w: down, prev: nv})
			record(down)
			pu, up = down, pu
		} else {
			nv, up = down, nv
		}
		cur, err := segOf(pu, nv, up)
		if err != nil {
			return nil, err
		}
		if cur == start {
			break // period complete
		}
	}
	return seeds, nil
}

// findRiverEdge locates an edge separating a positive region from a negative
// one. For x² − n·y² the starting edge (1,0)/(0,1) already qualifies; in
// general, descend along the topograph in the direction that shrinks |f|.
func (f Form) findRiverEdge() (positive, negative Vec, err error) {
	u, w := vec(1, 0), vec(0, 1)
	for step := 0; step < 20000; step++ {
		fu, fw := f.evalVec(u), f.evalVec(w)
		if fu.Sign() == 0 || fw.Sign() == 0 {
			return Vec{}, Vec{}, fmt.Errorf("hit a lake while seeking the river of %s", f)
		}
		if fu.Sign() > 0 && fw.Sign() < 0 {
			return u, w, nil
		}
		if fu.Sign() < 0 && fw.Sign() > 0 {
			return w, u, nil
		}
		// Same sign on both sides: slide toward smaller |values|. The two
		// candidate neighbors are u+w and u−w; pick the one with smaller |f|.
		sum, diff := u.add(w), u.sub(w)
		fs, fd := new(big.Int).Abs(f.evalVec(sum)), new(big.Int).Abs(f.evalVec(diff))
		var next Vec
		if fs.Cmp(fd) <= 0 {
			next = sum
		} else {
			next = diff
		}
		// Replace the side with the larger |value|.
		au, aw := new(big.Int).Abs(fu), new(big.Int).Abs(fw)
		if au.Cmp(aw) >= 0 {
			u = next.normalize()
		} else {
			w = next.normalize()
		}
	}
	return Vec{}, Vec{}, fmt.Errorf("river of %s not found (runaway descent)", f)
}

// Represents reports whether f represents t > 0 primitively, with a witness.
// Exact for any non-square discriminant: the search space is the finite band
// of topograph regions with values ≤ t.
func (f Form) Represents(t int64) (Vec, bool, error) {
	if t <= 0 {
		return Vec{}, false, fmt.Errorf("Represents requires t > 0")
	}
	values, err := f.ValuesUpTo(t)
	if err != nil {
		return Vec{}, false, err
	}
	v, ok := values[t]
	return v, ok, nil
}
