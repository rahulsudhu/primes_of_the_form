// Package qf classifies binary integral quadratic forms via Conway's
// topograph and determines which primes they represent, following
// "Quadratic Forms" (T. Browning's Berkeley notes), Section 10.
package qf

import (
	"math/bits"
	"sort"
)

// Mod returns the least non-negative residue of a modulo m (m > 0).
// Go's % operator returns negative residues for negative a; number theory
// wants 0 <= Mod(a, m) < m.
func Mod(a, m int64) int64 {
	r := a % m
	if r < 0 {
		r += m
	}
	return r
}

// Gcd returns the non-negative greatest common divisor of a and b.
func Gcd(a, b int64) int64 {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// Gcd3 returns gcd(a, b, c); used for the primitivity test gcd(a, h, b) = 1.
func Gcd3(a, b, c int64) int64 {
	return Gcd(Gcd(a, b), c)
}

// ISqrt returns the integer square root floor(sqrt(n)) for n >= 0.
func ISqrt(n int64) int64 {
	if n < 0 {
		panic("ISqrt of negative number")
	}
	if n < 2 {
		return n
	}
	// Newton's method with an initial guess from the FPU-free bit length.
	x := int64(1) << ((bits.Len64(uint64(n)) + 1) / 2)
	for {
		y := (x + n/x) / 2
		if y >= x {
			break
		}
		x = y
	}
	if x*x > n {
		x--
	}
	return x
}

// SquareRoot reports whether n is a perfect square, and its root if so.
func SquareRoot(n int64) (int64, bool) {
	if n < 0 {
		return 0, false
	}
	r := ISqrt(n)
	return r, r*r == n
}

// ---------------------------------------------------------------------------
// Modular arithmetic on uint64 (safe against overflow via 128-bit products).
// ---------------------------------------------------------------------------

func mulMod(a, b, m uint64) uint64 {
	hi, lo := bits.Mul64(a, b)
	_, rem := bits.Div64(hi%m, lo, m)
	return rem
}

func powMod(base, exp, m uint64) uint64 {
	if m == 1 {
		return 0
	}
	result := uint64(1)
	base %= m
	for exp > 0 {
		if exp&1 == 1 {
			result = mulMod(result, base, m)
		}
		base = mulMod(base, base, m)
		exp >>= 1
	}
	return result
}

// ModInverse returns x with a*x ≡ 1 (mod m), assuming gcd(a, m) = 1 and m > 0.
func ModInverse(a, m int64) int64 {
	// Extended Euclid.
	old_r, r := Mod(a, m), m
	old_s, s := int64(1), int64(0)
	for r != 0 {
		q := old_r / r
		old_r, r = r, old_r-q*r
		old_s, s = s, old_s-q*s
	}
	if old_r != 1 {
		panic("ModInverse: arguments not coprime")
	}
	return Mod(old_s, m)
}

// ---------------------------------------------------------------------------
// Primality and factorization (Miller-Rabin + Pollard rho), so that divisor
// enumeration never resorts to trial division up to sqrt(n).
// ---------------------------------------------------------------------------

// IsPrime is a deterministic Miller-Rabin test for uint64.
func IsPrime(n uint64) bool {
	if n < 2 {
		return false
	}
	for _, p := range []uint64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37} {
		if n%p == 0 {
			return n == p
		}
	}
	d := n - 1
	r := 0
	for d&1 == 0 {
		d >>= 1
		r++
	}
	// This base set is deterministic for all n < 2^64.
	for _, a := range []uint64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37} {
		x := powMod(a, d, n)
		if x == 1 || x == n-1 {
			continue
		}
		composite := true
		for i := 0; i < r-1; i++ {
			x = mulMod(x, x, n)
			if x == n-1 {
				composite = false
				break
			}
		}
		if composite {
			return false
		}
	}
	return true
}

func pollardRho(n uint64) uint64 {
	if n%2 == 0 {
		return 2
	}
	for c := uint64(1); ; c++ {
		f := func(x uint64) uint64 { return (mulMod(x, x, n) + c) % n }
		x, y, d := uint64(2), uint64(2), uint64(1)
		for d == 1 {
			x = f(x)
			y = f(f(y))
			diff := x - y
			if x < y {
				diff = y - x
			}
			d = uint64(Gcd(int64(diff), int64(n)))
		}
		if d != n {
			return d
		}
	}
}

// PrimePower is one entry of a factorization.
type PrimePower struct {
	P int64 // prime
	E int   // exponent
}

// Factor returns the prime factorization of n > 0, sorted by prime.
func Factor(n int64) []PrimePower {
	if n <= 0 {
		panic("Factor requires n > 0")
	}
	counts := map[uint64]int{}
	var recurse func(m uint64)
	recurse = func(m uint64) {
		if m == 1 {
			return
		}
		if IsPrime(m) {
			counts[m]++
			return
		}
		d := pollardRho(m)
		recurse(d)
		recurse(m / d)
	}
	recurse(uint64(n))

	factors := make([]PrimePower, 0, len(counts))
	for p, e := range counts {
		factors = append(factors, PrimePower{P: int64(p), E: e})
	}
	sort.Slice(factors, func(i, j int) bool { return factors[i].P < factors[j].P })
	return factors
}

// Divisors returns all positive divisors of n > 0 in ascending order,
// built from the prime factorization rather than a linear sweep.
func Divisors(n int64) []int64 {
	divs := []int64{1}
	for _, pp := range Factor(n) {
		grown := make([]int64, 0, len(divs)*(pp.E+1))
		grown = append(grown, divs...)
		power := int64(1)
		for e := 0; e < pp.E; e++ {
			power *= pp.P
			for _, d := range divs {
				grown = append(grown, d*power)
			}
		}
		divs = grown
	}
	sort.Slice(divs, func(i, j int) bool { return divs[i] < divs[j] })
	return divs
}

// OddPrimeDivisors returns the distinct odd primes dividing n (n != 0).
func OddPrimeDivisors(n int64) []int64 {
	if n < 0 {
		n = -n
	}
	for n%2 == 0 {
		n /= 2
	}
	var primes []int64
	for _, pp := range Factor(n) {
		primes = append(primes, pp.P)
	}
	return primes
}

// Legendre computes the Legendre symbol (a/p) for an odd prime p,
// via Euler's criterion: a^((p-1)/2) mod p.
func Legendre(a, p int64) int {
	a = Mod(a, p)
	if a == 0 {
		return 0
	}
	r := powMod(uint64(a), uint64((p-1)/2), uint64(p))
	if r == 1 {
		return 1
	}
	return -1
}

// CRTPair combines r1 (mod m1) and r2 (mod m2) for coprime m1, m2 into the
// unique residue mod m1*m2. The intermediate product is taken with 128-bit
// arithmetic so large moduli cannot overflow.
func CRTPair(r1, m1, r2, m2 int64) int64 {
	inv := ModInverse(m1, m2)
	t := mulMod(uint64(Mod(r2-r1, m2)), uint64(inv), uint64(m2))
	return r1 + m1*int64(t)
}
