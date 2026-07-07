package qf

import (
	"math/rand"
	"reflect"
	"testing"
)

func TestMod(t *testing.T) {
	cases := []struct{ a, m, want int64 }{
		{7, 4, 3}, {-7, 4, 1}, {-4, 16, 12}, {-20, 16, 12}, {-56, 32, 8},
		{-8, 32, 24}, {-32, 32, 0}, {0, 5, 0}, {-1, 5, 4},
	}
	for _, c := range cases {
		if got := Mod(c.a, c.m); got != c.want {
			t.Errorf("Mod(%d, %d) = %d, want %d", c.a, c.m, got, c.want)
		}
	}
}

func TestISqrt(t *testing.T) {
	for n := int64(0); n <= 10000; n++ {
		r := ISqrt(n)
		if r*r > n || (r+1)*(r+1) <= n {
			t.Fatalf("ISqrt(%d) = %d is wrong", n, r)
		}
	}
	big := int64(3037000499) // floor(sqrt(2^63 - 1))
	if got := ISqrt(1<<63 - 1); got != big {
		t.Errorf("ISqrt(2^63-1) = %d, want %d", got, big)
	}
}

func TestSquareRoot(t *testing.T) {
	if _, ok := SquareRoot(20); ok {
		t.Error("20 is not a square")
	}
	if r, ok := SquareRoot(144); !ok || r != 12 {
		t.Errorf("SquareRoot(144) = %d, %v", r, ok)
	}
	if _, ok := SquareRoot(-4); ok {
		t.Error("negative numbers are not squares")
	}
}

func TestIsPrime(t *testing.T) {
	primes := []uint64{2, 3, 5, 7, 61, 97, 7919, 2147483647, 1000000007, 18446744073709551557}
	for _, p := range primes {
		if !IsPrime(p) {
			t.Errorf("IsPrime(%d) = false, want true", p)
		}
	}
	composites := []uint64{0, 1, 4, 561, 6601, 25326001, 3215031751, 3825123056546413051}
	for _, c := range composites {
		if IsPrime(c) {
			t.Errorf("IsPrime(%d) = true, want false", c)
		}
	}
}

func TestFactor(t *testing.T) {
	cases := map[int64][]PrimePower{
		1:       {},
		2:       {{2, 1}},
		56:      {{2, 3}, {7, 1}},
		7392:    {{2, 5}, {3, 1}, {7, 1}, {11, 1}},
		1848:    {{2, 3}, {3, 1}, {7, 1}, {11, 1}},
		9699690: {{2, 1}, {3, 1}, {5, 1}, {7, 1}, {11, 1}, {13, 1}, {17, 1}, {19, 1}},
	}
	for n, want := range cases {
		got := Factor(n)
		if len(got) == 0 && len(want) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Factor(%d) = %v, want %v", n, got, want)
		}
	}
	// A 60-bit semiprime exercises Pollard rho.
	p, q := int64(1000000007), int64(998244353)
	got := Factor(p * q)
	want := []PrimePower{{q, 1}, {p, 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Factor(big semiprime) = %v, want %v", got, want)
	}
}

func TestDivisors(t *testing.T) {
	if got, want := Divisors(12), []int64{1, 2, 3, 4, 6, 12}; !reflect.DeepEqual(got, want) {
		t.Errorf("Divisors(12) = %v, want %v", got, want)
	}
	if got, want := Divisors(1), []int64{1}; !reflect.DeepEqual(got, want) {
		t.Errorf("Divisors(1) = %v, want %v", got, want)
	}
	if got := Divisors(7 * 11 * 13); len(got) != 8 {
		t.Errorf("Divisors(1001) has %d entries, want 8", len(got))
	}
}

func TestOddPrimeDivisors(t *testing.T) {
	if got, want := OddPrimeDivisors(-56), []int64{7}; !reflect.DeepEqual(got, want) {
		t.Errorf("OddPrimeDivisors(-56) = %v, want %v", got, want)
	}
	if got, want := OddPrimeDivisors(-7392), []int64{3, 7, 11}; !reflect.DeepEqual(got, want) {
		t.Errorf("OddPrimeDivisors(-7392) = %v, want %v", got, want)
	}
	if got := OddPrimeDivisors(64); len(got) != 0 {
		t.Errorf("OddPrimeDivisors(64) = %v, want empty", got)
	}
}

func TestLegendre(t *testing.T) {
	// Quadratic residues mod 7 are {1, 2, 4}.
	for a, want := range map[int64]int{1: 1, 2: 1, 3: -1, 4: 1, 5: -1, 6: -1, 7: 0, 9: 1} {
		if got := Legendre(a, 7); got != want {
			t.Errorf("Legendre(%d, 7) = %d, want %d", a, got, want)
		}
	}
	// Second supplement: (2/p) = 1 iff p ≡ ±1 (mod 8).
	for _, p := range []int64{7, 17, 23, 31, 41, 47} {
		if Legendre(2, p) != 1 {
			t.Errorf("Legendre(2, %d) should be 1", p)
		}
	}
	for _, p := range []int64{3, 5, 11, 13, 19, 29} {
		if Legendre(2, p) != -1 {
			t.Errorf("Legendre(2, %d) should be -1", p)
		}
	}
}

func TestModInverse(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 1000; i++ {
		m := rng.Int63n(1_000_000) + 2
		a := rng.Int63n(m-1) + 1
		if Gcd(a, m) != 1 {
			continue
		}
		inv := ModInverse(a, m)
		if Mod(a*inv, m) != 1 {
			t.Fatalf("ModInverse(%d, %d) = %d is wrong", a, m, inv)
		}
	}
}

func TestCRTPair(t *testing.T) {
	// 1 mod 4 and 4 mod 5 combine to 9 mod 20 (the x²+5y² class).
	if got := CRTPair(1, 4, 4, 5); got != 9 {
		t.Errorf("CRTPair(1,4,4,5) = %d, want 9", got)
	}
	rng := rand.New(rand.NewSource(2))
	for i := 0; i < 500; i++ {
		m1 := rng.Int63n(10_000) + 2
		m2 := rng.Int63n(10_000) + 2
		if Gcd(m1, m2) != 1 {
			continue
		}
		r1, r2 := rng.Int63n(m1), rng.Int63n(m2)
		r := CRTPair(r1, m1, r2, m2)
		if r < 0 || r >= m1*m2 || Mod(r, m1) != r1 || Mod(r, m2) != r2 {
			t.Fatalf("CRTPair(%d,%d,%d,%d) = %d is wrong", r1, m1, r2, m2, r)
		}
	}
	// Large moduli must not overflow.
	m1, m2 := int64(1_000_003), int64(999_999_937)
	r := CRTPair(123, m1, 456, m2)
	if Mod(r, m1) != 123 || Mod(r, m2) != 456 {
		t.Errorf("CRTPair large moduli wrong: %d", r)
	}
}
