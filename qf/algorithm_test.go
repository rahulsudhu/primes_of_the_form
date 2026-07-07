package qf

import (
	"reflect"
	"testing"
)

func sievePrimes(limit int64) []int64 {
	composite := make([]bool, limit+1)
	var primes []int64
	for p := int64(2); p <= limit; p++ {
		if composite[p] {
			continue
		}
		primes = append(primes, p)
		for q := p * p; q <= limit; q += p {
			composite[q] = true
		}
	}
	return primes
}

// representsDefinite checks p = x² + n·y² (n > 0) directly.
func representsDefinite(n, p int64) bool {
	for y := int64(0); n*y*y <= p; y++ {
		if _, ok := SquareRoot(p - n*y*y); ok {
			return true
		}
	}
	return false
}

func mustRun(t *testing.T, n int64) *Result {
	t.Helper()
	res, err := Run(n, Options{})
	if err != nil {
		t.Fatalf("Run(%d): %v", n, err)
	}
	return res
}

// Exact expected outputs (paper Examples 40-44 and literature results
// verified against Skenderi, REU 2018, Theorem 3.7 and Cox).
func TestRunKnownClassifications(t *testing.T) {
	cases := []struct {
		n       int64
		modulus int64
		classes []int64
		exact   bool
	}{
		{1, 4, []int64{1}, true}, // Fermat
		{2, 8, []int64{1, 3}, true},
		{3, 3, []int64{1}, true},
		{5, 20, []int64{1, 9}, true}, // Example 41
		{6, 24, []int64{1, 7}, true},
		{7, 7, []int64{1, 2, 4}, true},
		{8, 8, []int64{1}, true}, // Example 43
		{10, 40, []int64{1, 9, 11, 19}, true},
		{13, 52, []int64{1, 9, 17, 25, 29, 49}, true},
		{14, 56, []int64{1, 9, 15, 23, 25, 39}, false}, // Example 44
		{15, 15, []int64{1, 4}, true},
		{21, 84, []int64{1, 25, 37}, true},
		{22, 88, []int64{1, 9, 15, 23, 25, 31, 47, 49, 71, 81}, true},
		{30, 120, []int64{1, 31, 49, 79}, true},
		{-2, 8, []int64{1, 7}, true}, // x²−2y²
		{-3, 12, []int64{1}, true},
		{-5, 5, []int64{1, 4}, true}, // Example 40
		{-7, 28, []int64{1, 9, 25}, true},
		{-8, 8, []int64{1}, true}, // Example 42
	}
	for _, c := range cases {
		res := mustRun(t, c.n)
		if res.Modulus != c.modulus || !reflect.DeepEqual(res.Classes, c.classes) {
			t.Errorf("n=%d: p ≡ %v (mod %d), want %v (mod %d)",
				c.n, res.Classes, res.Modulus, c.classes, c.modulus)
		}
		if res.Exact != c.exact {
			t.Errorf("n=%d: Exact=%v, want %v", c.n, res.Exact, c.exact)
		}
	}
}

func TestRunSpecialPrimes(t *testing.T) {
	// x²+5y²: represents 5 (= 0²+5·1²) but not 2 (Example 41).
	res := mustRun(t, 5)
	want := map[int64]bool{2: false, 5: true}
	for _, sp := range res.SpecialPrimes {
		if sp.Represented != want[sp.P] {
			t.Errorf("n=5 special prime %d: represented=%v, want %v", sp.P, sp.Represented, want[sp.P])
		}
	}
	// x²+14y²: represents neither 2 nor 7 (Example 44).
	res = mustRun(t, 14)
	for _, sp := range res.SpecialPrimes {
		if sp.Represented {
			t.Errorf("n=14 special prime %d should not be represented", sp.P)
		}
	}
	// x²−2y²: represents 2 = 2² − 2·1².
	res = mustRun(t, -2)
	for _, sp := range res.SpecialPrimes {
		if sp.P == 2 && !sp.Represented {
			t.Error("n=−2: 2 should be represented")
		}
	}
}

// For every n, congruence membership must be NECESSARY for representation;
// when Exact, it must also be SUFFICIENT. Verified against an independent
// representation test over all primes up to a bound.
func TestRunNecessaryAndSufficient(t *testing.T) {
	definite := []int64{1, 2, 3, 5, 6, 11, 14, 17, 21, 26, 30, 42, 89, 105, 210}
	indefinite := []int64{-2, -3, -5, -6, -7, -10, -13, -15, -19, -34, -79}
	const bound = 3000
	primes := sievePrimes(bound)

	for _, n := range append(definite, indefinite...) {
		res := mustRun(t, n)
		inClass := map[int64]bool{}
		for _, d := range res.Classes {
			inClass[d] = true
		}

		// Independent representation test.
		represented := map[int64]bool{}
		if n > 0 {
			for _, p := range primes {
				represented[p] = representsDefinite(n, p)
			}
		} else {
			values, err := Principal(n).ValuesUpTo(bound)
			if err != nil {
				t.Fatalf("n=%d: %v", n, err)
			}
			for _, p := range primes {
				_, represented[p] = values[p]
			}
		}

		for _, p := range primes {
			if p == 2 || Mod(res.D, p) == 0 {
				continue // special primes handled separately
			}
			member := inClass[Mod(p, res.Modulus)]
			if represented[p] && !member {
				t.Errorf("n=%d: represented prime %d violates p ≡ %v (mod %d)",
					n, p, res.Classes, res.Modulus)
			}
			if res.Exact && member && !represented[p] {
				t.Errorf("n=%d (exact): prime %d ≡ %d (mod %d) is not represented",
					n, p, Mod(p, res.Modulus), res.Modulus)
			}
		}

		// Special primes must agree with the independent test too.
		for _, sp := range res.SpecialPrimes {
			if sp.P <= bound && sp.Represented != represented[sp.P] {
				t.Errorf("n=%d: special prime %d represented=%v, independent says %v",
					n, sp.P, sp.Represented, represented[sp.P])
			}
		}
	}
}

// Large idoneal n: the congruences are exact and empirically tight.
// n = 462: Δ = −1848, H = 8 = 2^(μ−1); n = 1848 (the largest known idoneal
// number): Δ = −7392, H = 16 = 2^(μ−1).
func TestRunLargeIdoneal(t *testing.T) {
	cases := []struct {
		n       int64
		wantH   int
		wantMod int64
		wantLen int
	}{
		{462, 8, 1848, 30},
		{1848, 16, 1848, 15},
	}
	const bound = 200000
	primes := sievePrimes(bound)

	for _, c := range cases {
		res := mustRun(t, c.n)
		if res.Classification.H() != c.wantH {
			t.Errorf("n=%d: H = %d, want %d", c.n, res.Classification.H(), c.wantH)
		}
		if !res.Exact {
			t.Errorf("n=%d should be exact (idoneal)", c.n)
		}
		if res.Modulus != c.wantMod || len(res.Classes) != c.wantLen {
			t.Errorf("n=%d: %d classes mod %d, want %d mod %d",
				c.n, len(res.Classes), res.Modulus, c.wantLen, c.wantMod)
		}

		// Empirical set equality: the residues of represented primes must be
		// exactly the computed classes, and every computed class must occur.
		inClass := map[int64]bool{}
		for _, d := range res.Classes {
			inClass[d] = true
		}
		seen := map[int64]bool{}
		for _, p := range primes {
			if p == 2 || Mod(res.D, p) == 0 {
				continue
			}
			r := Mod(p, res.Modulus)
			if representsDefinite(c.n, p) {
				if !inClass[r] {
					t.Errorf("n=%d: represented prime %d has residue %d outside classes", c.n, p, r)
				}
				seen[r] = true
			} else if res.Exact && inClass[r] {
				t.Errorf("n=%d: prime %d in class %d not represented", c.n, p, r)
			}
		}
		for _, d := range res.Classes {
			if !seen[d] {
				t.Errorf("n=%d: class %d never realized by a represented prime ≤ %d", c.n, d, bound)
			}
		}
	}
}

// A large non-idoneal n: classes are necessary only, and the tool must say so.
func TestRunLargeNonExact(t *testing.T) {
	res := mustRun(t, 322) // Δ = −1288 = −8·7·23
	if res.Exact {
		t.Error("n=322 should not be exact")
	}
	primes := sievePrimes(50000)
	inClass := map[int64]bool{}
	for _, d := range res.Classes {
		inClass[d] = true
	}
	violated := false
	for _, p := range primes {
		if p == 2 || Mod(res.D, p) == 0 {
			continue
		}
		if representsDefinite(322, p) && !inClass[Mod(p, res.Modulus)] {
			t.Errorf("n=322: represented prime %d outside classes", p)
		}
		// Non-exactness must be visible: some prime in a class is NOT represented.
		if inClass[Mod(p, res.Modulus)] && !representsDefinite(322, p) {
			violated = true
		}
	}
	if !violated {
		t.Error("n=322: expected some congruence-class prime to be unrepresented (necessary-only)")
	}
}

func TestRunErrors(t *testing.T) {
	for _, n := range []int64{0, -1, -4, -9, -144} {
		if _, err := Run(n, Options{}); err == nil {
			t.Errorf("Run(%d) should fail (square or degenerate discriminant)", n)
		}
	}
}

// The class cap must leave Count exact while skipping enumeration.
func TestRunClassCap(t *testing.T) {
	res, err := Run(1000003, Options{MaxClasses: 100}) // prime n ≡ 3 (mod 4)
	if err != nil {
		t.Fatal(err)
	}
	if res.Classes != nil {
		t.Error("expected class enumeration to be skipped")
	}
	if res.Count.Int64() != (1000003-1)/2 {
		t.Errorf("Count = %s, want %d", res.Count, (1000003-1)/2)
	}
}
