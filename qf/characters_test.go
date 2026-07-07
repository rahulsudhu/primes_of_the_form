package qf

import (
	"reflect"
	"testing"
)

func mustChars(t *testing.T, D int64) *CharacterSystem {
	t.Helper()
	cs, err := NewCharacterSystem(D)
	if err != nil {
		t.Fatalf("NewCharacterSystem(%d): %v", D, err)
	}
	return cs
}

// The Section 9 table: which characters appear for each Δ (mod 16/32) case.
func TestCharacterSystemShape(t *testing.T) {
	cases := []struct {
		D       int64
		two     TwoAdicKind
		odd     []int64
		mu      int
		modulus int64
	}{
		{-20, TwoChiMinus1, []int64{5}, 2, 20},          // −20 ≡ 12 (mod 16)
		{20, TwoNone, []int64{5}, 1, 5},                 // 20 ≡ 4 (mod 16)
		{-32, TwoChiBoth, []int64{}, 2, 8},              // −32 ≡ 0 (mod 32)
		{32, TwoChiBoth, []int64{}, 2, 8},               // 32 ≡ 0 (mod 32)
		{-56, TwoChi2, []int64{7}, 2, 56},               // −56 ≡ 8 (mod 32)
		{-8, TwoChiMinus2, []int64{}, 1, 8},             // −8 ≡ 24 (mod 32)
		{8, TwoChi2, []int64{}, 1, 8},                   // 8 ≡ 8 (mod 32)
		{-4, TwoChiMinus1, []int64{}, 1, 4},             // −4 ≡ 12 (mod 16)
		{-16, TwoChiMinus1, []int64{}, 1, 4},            // −16 ≡ 16 (mod 32)
		{-12, TwoNone, []int64{3}, 1, 3},                // −12 ≡ 4 (mod 16)
		{221, TwoNone, []int64{13, 17}, 2, 221},         // 221 ≡ 1 (mod 4)
		{-7392, TwoChiBoth, []int64{3, 7, 11}, 5, 1848}, // 0 (mod 32)
		{-24, TwoChi2, []int64{3}, 2, 24},               // −24 ≡ 8 (mod 32)
		{12, TwoChiMinus1, []int64{3}, 2, 12},           // 12 ≡ 12 (mod 16)
	}
	for _, c := range cases {
		cs := mustChars(t, c.D)
		if cs.Two != c.two {
			t.Errorf("Δ=%d: two-adic kind %v, want %v", c.D, cs.Two, c.two)
		}
		if len(cs.OddPrimes) != len(c.odd) || (len(c.odd) > 0 && !reflect.DeepEqual(cs.OddPrimes, c.odd)) {
			t.Errorf("Δ=%d: odd primes %v, want %v", c.D, cs.OddPrimes, c.odd)
		}
		if cs.Mu != c.mu {
			t.Errorf("Δ=%d: μ = %d, want %d", c.D, cs.Mu, c.mu)
		}
		if cs.Modulus() != c.modulus {
			t.Errorf("Δ=%d: modulus %d, want %d", c.D, cs.Modulus(), c.modulus)
		}
	}
}

func TestCharacterSystemRejectsSquares(t *testing.T) {
	for _, D := range []int64{0, 4, 16, 25} {
		if _, err := NewCharacterSystem(D); err == nil {
			t.Errorf("Δ=%d should be rejected", D)
		}
	}
}

// Example 28: the genus of every class of Δ = ±20, ±32.
func TestGenusExample28(t *testing.T) {
	cases := []struct {
		D    int64
		want map[string][]int
	}{
		{20, map[string][]int{"x² - 5y²": {1}}},
		{-20, map[string][]int{
			"x² + 5y²":        {1, 1},
			"2x² + 2xy + 3y²": {-1, -1},
		}},
		{32, map[string][]int{
			"x² - 8y²": {1, 1},
			"8x² - y²": {-1, 1},
		}},
		{-32, map[string][]int{
			"x² + 8y²":        {1, 1},
			"3x² + 2xy + 3y²": {-1, -1},
		}},
	}
	for _, c := range cases {
		cl, err := Classify(c.D)
		if err != nil {
			t.Fatalf("Classify(%d): %v", c.D, err)
		}
		if len(cl.Classes) != len(c.want) {
			t.Fatalf("Δ=%d: %d classes, want %d", c.D, len(cl.Classes), len(c.want))
		}
		for _, class := range cl.Classes {
			want, ok := c.want[class.Rep.String()]
			if !ok {
				t.Errorf("Δ=%d: unexpected class %s", c.D, class.Rep)
				continue
			}
			if !reflect.DeepEqual(class.Genus, want) {
				t.Errorf("Δ=%d %s: genus %v, want %v", c.D, class.Rep, class.Genus, want)
			}
		}
	}
}

// Example 29: the genus on C(−56): two classes per genus.
func TestGenusExample29(t *testing.T) {
	cl, err := Classify(-56)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]int{
		"x² + 14y²":       {1, 1},
		"2x² + 7y²":       {1, 1},
		"3x² + 2xy + 5y²": {-1, -1},
		"5x² + 2xy + 3y²": {-1, -1},
	}
	for _, class := range cl.Classes {
		if !reflect.DeepEqual(class.Genus, want[class.Rep.String()]) {
			t.Errorf("Δ=−56 %s: genus %v, want %v", class.Rep, class.Genus, want[class.Rep.String()])
		}
	}
	if cl.GenusInjective {
		t.Error("Δ=−56 genus should NOT be injective (H=4, genera=2)")
	}
	if cl.Chars.NumGenera() != 2 {
		t.Errorf("Δ=−56: %d genera, want 2", cl.Chars.NumGenera())
	}
}

// Structural checks across both Section 11 tables:
// #ambiguous = 2^(μ−1) = #genera (equations (3)-(5)), the principal class is
// unique with all-+1 genus, and genus injectivity ⟺ H = 2^(μ−1).
func TestGenusStructureAgainstTables(t *testing.T) {
	check := func(D int64, H int) {
		cl, err := Classify(D)
		if err != nil {
			t.Fatalf("Classify(%d): %v", D, err)
		}
		if cl.H() != H {
			t.Errorf("Δ=%d: H=%d, want %d", D, cl.H(), H)
		}
		if got, want := cl.AmbiguousCount(), cl.Chars.NumGenera(); got != want {
			t.Errorf("Δ=%d: %d ambiguous classes, want 2^(μ−1) = %d", D, got, want)
		}
		principal := 0
		for _, class := range cl.Classes {
			if class.Principal {
				principal++
				for _, s := range class.Genus {
					if s != 1 {
						t.Errorf("Δ=%d: principal class %s has genus %v, want all +1", D, class.Rep, class.Genus)
					}
				}
			}
		}
		if principal != 1 {
			t.Errorf("Δ=%d: %d principal classes, want 1", D, principal)
		}
		// Distinct genus signatures must number exactly 2^(μ−1).
		sigs := map[string]bool{}
		for _, class := range cl.Classes {
			sigs[SignatureString(class.Genus)] = true
		}
		if len(sigs) != cl.Chars.NumGenera() {
			t.Errorf("Δ=%d: %d distinct genera among classes, want %d", D, len(sigs), cl.Chars.NumGenera())
		}
		if cl.GenusInjective != (cl.H() == cl.Chars.NumGenera()) {
			t.Errorf("Δ=%d: GenusInjective inconsistent", D)
		}
	}
	for D, H := range classNumbersNegative {
		check(D, H)
	}
	for D, row := range riverTable {
		check(D, row.h)
	}
}
