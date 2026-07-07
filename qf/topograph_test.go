package qf

import (
	"math/big"
	"testing"
)

// bruteForceValues collects the positive values ≤ bound of f at primitive
// vectors within a window; used only to validate the topograph walk.
func bruteForceValues(f Form, bound, window int64) map[int64]bool {
	out := map[int64]bool{}
	for x := int64(0); x <= window; x++ {
		for y := -window; y <= window; y++ {
			if x == 0 && y <= 0 || Gcd(x, y) != 1 {
				continue
			}
			if v := f.Eval(x, y); v > 0 && v <= bound {
				out[v] = true
			}
		}
	}
	return out
}

func checkValues(t *testing.T, f Form, bound, window int64) {
	t.Helper()
	got, err := f.ValuesUpTo(bound)
	if err != nil {
		t.Fatalf("%s ValuesUpTo: %v", f, err)
	}
	want := bruteForceValues(f, bound, window)
	for v := range want {
		if _, ok := got[v]; !ok {
			t.Errorf("%s: topograph walk missed value %d", f, v)
		}
	}
	for v, witness := range got {
		if !want[v] {
			t.Errorf("%s: topograph walk found %d not seen by brute force (window too small or bug)", f, v)
		}
		// The witness must actually evaluate to v.
		if val := f.evalVec(witness); val.Cmp(big.NewInt(v)) != 0 {
			t.Errorf("%s: witness %s gives %s, not %d", f, witness, val, v)
		}
	}
}

func TestValuesUpToDefinite(t *testing.T) {
	forms := []Form{
		{1, 0, 5},   // x²+5y², well found immediately
		{2, 2, 3},   // simple well
		{3, 2, 5},   // Δ=−56, non-symmetric well
		{4, 1, 12},  // Δ=−191
		{6, 5, 9},   // Δ=−191, reduction required to reach the well
		{31, 21, 4}, // needs several reduction steps
		{1, 0, 14},
		{2, 0, 7},
	}
	for _, f := range forms {
		checkValues(t, f, 300, 200)
	}
}

func TestValuesUpToIndefinite(t *testing.T) {
	forms := []Form{
		{1, 0, -5},   // Δ=20
		{1, 0, -2},   // Δ=8
		{1, 0, -8},   // Δ=32
		{8, 0, -1},   // Δ=32, other class
		{5, 1, -11},  // Δ=221
		{11, -1, -5}, // Δ=221, mirror class
		{1, 0, -13},  // longer river period
		{7, 0, -1},   // Δ=28
	}
	for _, f := range forms {
		checkValues(t, f, 200, 400)
	}
}

// Representation of the special primes (2 and p | Δ) on small topographs,
// e.g. x²±5y² represent 5 but not 2.
func TestRepresentsRamified(t *testing.T) {
	cases := []struct {
		f    Form
		t    int64
		want bool
	}{
		{Form{1, 0, 5}, 5, true},
		{Form{1, 0, 5}, 2, false},
		{Form{1, 0, -5}, 5, true},
		{Form{1, 0, -5}, 2, false},
		{Form{1, 0, 14}, 2, false}, // x²+14y² represents neither 2 nor 7...
		{Form{1, 0, 14}, 7, false},
		{Form{2, 0, 7}, 2, true}, // ...but 2x²+7y² represents both
		{Form{2, 0, 7}, 7, true},
		{Form{1, 0, -2}, 2, true}, // 2 = 2² − 2·1²
		{Form{1, 0, -8}, 2, false},
		{Form{1, 0, 3}, 3, true},
		{Form{1, 0, -3}, 13, true}, // 13 = 4² − 3·1²
		{Form{1, 0, -3}, 2, false},
	}
	for _, c := range cases {
		witness, got, err := c.f.Represents(c.t)
		if err != nil {
			t.Fatalf("%s.Represents(%d): %v", c.f, c.t, err)
		}
		if got != c.want {
			t.Errorf("%s represents %d: got %v, want %v", c.f, c.t, got, c.want)
		}
		if got {
			if val := c.f.evalVec(witness); val.Cmp(big.NewInt(c.t)) != 0 {
				t.Errorf("%s: witness %s does not give %d", c.f, witness, c.t)
			}
		}
	}
}

// The prime 1 must be on the principal topograph and nowhere else (any two
// topographs of the same discriminant sharing a prime are equivalent or
// mirrors; 1 pins down the principal class).
func TestPrincipalRepresentsOne(t *testing.T) {
	for _, f := range []Form{{1, 0, 47}, {1, 0, -13}} {
		if _, ok, err := f.Represents(1); err != nil || !ok {
			t.Errorf("%s should represent 1 (err=%v)", f, err)
		}
	}
	// Non-principal classes of Δ=−188 must not represent 1.
	for _, f := range []Form{{3, 2, 16}, {7, 6, 8}} {
		if _, ok, err := f.Represents(1); err != nil || ok {
			t.Errorf("%s should not represent 1 (err=%v)", f, err)
		}
	}
}
