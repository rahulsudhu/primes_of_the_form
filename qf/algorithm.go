package qf

import (
	"fmt"
	"math/big"
)

// SpecialPrime records the fate of p = 2 or an odd prime p | Δ: such primes
// fall outside the congruence classification and are checked directly on the
// topograph of f.
type SpecialPrime struct {
	P           int64
	Represented bool
	Witness     Vec // valid when Represented
}

// Result is the full outcome of Run for f(x, y) = x² + n·y².
type Result struct {
	N    int64
	Form Form
	D    int64 // Δ = −4n

	Classification *Classification

	// Congruence output: an odd prime p ∤ Δ represented by f satisfies
	// p ≡ d (mod Modulus) for some d ∈ Classes. When Exact, the converse
	// holds too. Classes is nil if Count exceeded the enumeration cap.
	Modulus int64
	Classes []int64
	Count   *big.Int

	// Exact ⟺ the genus map is injective (one class per genus), i.e. every
	// primitive topograph of discriminant Δ has reflectional symmetry.
	// Otherwise the congruences are necessary only.
	Exact bool

	SpecialPrimes []SpecialPrime
}

// StepLogger receives progress narration; the CLI uses it to display the
// algorithm's steps with topograph drawings. Pass nil to disable.
type StepLogger func(format string, args ...any)

// Options tunes Run.
type Options struct {
	// MaxClasses caps how many congruence classes are enumerated (the exact
	// Count is always reported). <= 0 means unlimited.
	MaxClasses int64
	Log        StepLogger
}

// Run determines which primes are represented by f(x, y) = x² + n·y², for
// any nonzero integer n with −n not a perfect square. The six steps (see the
// package documentation for the full picture):
//
//  1. Discriminant: Δ = −4n; reject perfect squares, whose forms factor.
//  2. Classification: enumerate the classes of primitive forms of
//     discriminant Δ — wells for Δ < 0, periodic rivers for Δ > 0.
//  3. Exactness: the answer is a set of congruence classes exactly when the
//     genus map is injective, H(Δ) = 2^(μ−1); otherwise those classes are
//     necessary conditions only.
//  4. Special primes: 2 and the primes dividing Δ are outside the congruence
//     framework; decide each by an exact search of the topograph of f.
//  5. Genus of f: the target character signature; (+1, ..., +1) since the
//     principal form represents 1.
//  6. Congruences: glue the per-character conditions with CRT into residues
//     modulo the conductor.
func Run(n int64, opts Options) (*Result, error) {
	log := opts.Log
	if log == nil {
		log = func(string, ...any) {}
	}

	// Guard against overflow in downstream arithmetic: |Δ| and its divisor
	// products must stay comfortably inside int64.
	const maxN = int64(1) << 40
	if n == 0 {
		return nil, fmt.Errorf("n = 0: x² is degenerate (square discriminant 0, a topograph of lakes)")
	}
	if n < -maxN || n > maxN {
		return nil, fmt.Errorf("|n| too large (max %d)", maxN)
	}

	f := Principal(n)
	D := f.Discriminant() // −4n

	// Step 1: the discriminant must not be a perfect square — otherwise the
	// form factors into linear pieces and represents primes only trivially.
	if r, square := SquareRoot(D); square {
		return nil, fmt.Errorf(
			"x² + %d·y² = (x−%dy)(x+%dy) factors: Δ = %d is a perfect square and its topograph has lakes, so the classification does not apply",
			n, r/2, r/2, D)
	}
	log("step 1: f = %s has discriminant Δ = %d (not a perfect square) ✓", f, D)

	// Step 2: enumerate the finitely many classes of primitive forms of
	// discriminant Δ; the count H(Δ) drives the exactness test below.
	classification, err := Classify(D)
	if err != nil {
		return nil, err
	}
	kind := "wells (positive definite)"
	if D > 0 {
		kind = "periodic rivers (indefinite)"
	}
	log("step 2: classified C(%d) via %s: H(%d) = %d class(es)", D, kind, D, classification.H())

	principal := classification.PrincipalClass()
	if principal == nil {
		return nil, fmt.Errorf("internal error: no principal class found for Δ = %d", D)
	}

	// Step 3: congruences can only see the genus of a class, so they pin
	// down f itself exactly when each genus holds a single class.
	exact := classification.GenusInjective
	log("step 3: %d of %d topographs reflection-symmetric; genera = 2^(μ−1) = %d; genus injective: %v",
		classification.AmbiguousCount(), classification.H(), classification.Chars.NumGenera(), exact)

	// Step 4: 2 and the primes dividing Δ are not covered by the congruence
	// statement; each is decided by an exact topograph search (the regions
	// with values ≤ p form a finite band around the well or river).
	var specials []SpecialPrime
	specialCandidates := []int64{2}
	specialCandidates = append(specialCandidates, classification.Chars.OddPrimes...)
	for _, p := range specialCandidates {
		witness, represented, err := f.Represents(p)
		if err != nil {
			return nil, fmt.Errorf("searching topograph of %s for %d: %w", f, p, err)
		}
		specials = append(specials, SpecialPrime{P: p, Represented: represented, Witness: witness})
		if represented {
			log("step 4: p = %d is on the topograph of f: %d = f%s", p, p, witness)
		} else {
			log("step 4: p = %d is not on the topograph of f", p)
		}
	}

	// Step 5: the target genus. A represented odd prime p ∤ Δ must satisfy
	// χ(p) = genus of f; since f(1, 0) = 1 the genus is (+1, ..., +1).
	sig := classification.Chars.PrincipalSignature()
	log("step 5: genus of f = χ(1) = (%s)  [principal genus]", SignatureString(sig))

	// Step 6: convert the genus condition into explicit residues modulo the
	// conductor via CRT over the per-character local conditions.
	m, classes, count, err := classification.Chars.CongruenceClasses(sig, opts.MaxClasses)
	if err != nil {
		return nil, err
	}
	if classes != nil {
		log("step 6: CRT over %d character condition(s) gives %s class(es) mod %d", classification.Chars.Mu, count, m)
	} else {
		log("step 6: %s classes mod %d (enumeration skipped: above cap)", count, m)
	}

	return &Result{
		N:              n,
		Form:           f,
		D:              D,
		Classification: classification,
		Modulus:        m,
		Classes:        classes,
		Count:          count,
		Exact:          exact,
		SpecialPrimes:  specials,
	}, nil
}
