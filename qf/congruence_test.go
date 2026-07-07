package qf

import (
	"reflect"
	"testing"
)

func principalClasses(t *testing.T, D int64) (int64, []int64) {
	t.Helper()
	cs := mustChars(t, D)
	m, classes, count, err := cs.CongruenceClasses(cs.PrincipalSignature(), 0)
	if err != nil {
		t.Fatalf("CongruenceClasses(Δ=%d): %v", D, err)
	}
	if count.Int64() != int64(len(classes)) {
		t.Fatalf("Δ=%d: count %s != len(classes) %d", D, count, len(classes))
	}
	return m, classes
}

// Known exact classifications, from the paper (Examples 40-44) and the
// literature (Cox, "Primes of the Form x²+ny²"; verified against
// math.uchicago.edu/~may/REU2018/REUPapers/Skenderi.pdf Theorem 3.7).
func TestPrincipalCongruenceClasses(t *testing.T) {
	cases := []struct {
		D       int64 // discriminant of x² + ny² (D = −4n) or x² − ny² (D = 4n)
		wantM   int64
		want    []int64
		comment string
	}{
		{-4, 4, []int64{1}, "x²+y²: Fermat"},
		{-8, 8, []int64{1, 3}, "x²+2y²"},
		{-12, 3, []int64{1}, "x²+3y²"},
		{-20, 20, []int64{1, 9}, "x²+5y² (Example 41)"},
		{-24, 24, []int64{1, 7}, "x²+6y²"},
		{-28, 7, []int64{1, 2, 4}, "x²+7y²"},
		{-32, 8, []int64{1}, "x²+8y² (Example 43)"},
		{-40, 40, []int64{1, 9, 11, 19}, "x²+10y²"},
		{-52, 52, []int64{1, 9, 17, 25, 29, 49}, "x²+13y²"},
		{-56, 56, []int64{1, 9, 15, 23, 25, 39}, "x²+14y² (Example 44, necessary only)"},
		// Literature states x²+15y² as p ≡ 1,19,31,49 (mod 60); Δ=−60 ≡ 4 (mod 16)
		// has no 2-adic character, so the minimal statement is mod 15 (see
		// TestModulusIsMinimal below for the equivalence).
		{-60, 15, []int64{1, 4}, "x²+15y²"},
		{-84, 84, []int64{1, 25, 37}, "x²+21y²"},
		{-120, 120, []int64{1, 31, 49, 79}, "x²+30y²"},
		{20, 5, []int64{1, 4}, "x²−5y² (Example 40)"},
		{8, 8, []int64{1, 7}, "x²−2y²"},
		{12, 12, []int64{1}, "x²−3y²"},
		{28, 28, []int64{1, 9, 25}, "x²−7y²"},
		{32, 8, []int64{1}, "x²−8y² (Example 42)"},
	}
	for _, c := range cases {
		m, classes := principalClasses(t, c.D)
		if m != c.wantM || !reflect.DeepEqual(classes, c.want) {
			t.Errorf("%s (Δ=%d): got p ≡ %v (mod %d), want %v (mod %d)",
				c.comment, c.D, classes, m, c.want, c.wantM)
		}
	}
}

// The non-principal genus of Δ = −56 (Example 44).
func TestNonPrincipalCongruenceClasses(t *testing.T) {
	cs := mustChars(t, -56)
	m, classes, _, err := cs.CongruenceClasses([]int{-1, -1}, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := []int64{3, 5, 13, 19, 27, 45}
	if m != 56 || !reflect.DeepEqual(classes, want) {
		t.Errorf("Δ=−56 non-principal: got %v (mod %d), want %v (mod 56)", classes, m, want)
	}
}

// Every residue produced must actually have the requested signature, and all
// residues with that signature must be produced (checked by a full sweep —
// in the test only, the implementation itself never sweeps).
func TestCongruenceClassesMatchSignatures(t *testing.T) {
	for _, D := range []int64{-20, -56, -84, -120, 221, 60, -7392} {
		cs := mustChars(t, D)
		for _, sig := range [][]int{cs.PrincipalSignature()} {
			m, classes, _, err := cs.CongruenceClasses(sig, 0)
			if err != nil {
				t.Fatal(err)
			}
			got := map[int64]bool{}
			for _, r := range classes {
				got[r] = true
			}
			for a := int64(0); a < m; a++ {
				if Gcd(a, cs.D) != 1 {
					if got[a] {
						t.Errorf("Δ=%d: residue %d not coprime to Δ", D, a)
					}
					continue
				}
				s, err := cs.Signature(a)
				if err != nil {
					t.Fatal(err)
				}
				want := reflect.DeepEqual(s, sig)
				if got[a] != want {
					t.Errorf("Δ=%d: residue %d included=%v, want %v", D, a, got[a], want)
				}
			}
		}
	}
}

// The literature states x²+15y² with modulus 60; our conductor is 15.
// Both must select the same primes.
func TestModulusIsMinimal(t *testing.T) {
	m, classes := principalClasses(t, -60)
	if m != 15 {
		t.Fatalf("Δ=−60 modulus = %d, want 15", m)
	}
	inClasses := map[int64]bool{}
	for _, r := range classes {
		inClasses[r] = true
	}
	want := map[int64]bool{1: true, 19: true, 31: true, 49: true}
	for r := int64(0); r < 60; r++ {
		if Gcd(r, 60) != 1 {
			continue
		}
		if inClasses[Mod(r, 15)] != want[r] {
			t.Errorf("residue %d mod 60: mod-15 statement disagrees with literature", r)
		}
	}
}

// The count must be exact and enumeration must be skipped above the cap.
// n = 1000003 is prime and ≡ 3 (mod 4), so Δ ≡ 4 (mod 16) has no 2-adic
// character and the conductor is p itself.
func TestCongruenceClassCap(t *testing.T) {
	const p = 1000003
	cs := mustChars(t, -4*p)
	m, classes, count, err := cs.CongruenceClasses(cs.PrincipalSignature(), 1000)
	if err != nil {
		t.Fatal(err)
	}
	if classes != nil {
		t.Error("expected enumeration to be skipped above cap")
	}
	if m != p {
		t.Errorf("modulus = %d, want %d", m, p)
	}
	if count.Int64() != (p-1)/2 {
		t.Errorf("count = %s, want %d", count, (p-1)/2)
	}
	// Without a cap the (p−1)/2 quadratic residues are enumerated.
	m, classes, _, err = cs.CongruenceClasses(cs.PrincipalSignature(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if int64(len(classes)) != (p-1)/2 {
		t.Errorf("enumerated %d classes, want %d", len(classes), (p-1)/2)
	}
	for _, r := range classes[:100] {
		if Legendre(r, p) != 1 {
			t.Fatalf("residue %d is not a QR mod %d", r, p)
		}
	}
	_ = m
}
