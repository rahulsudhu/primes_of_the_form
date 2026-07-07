package qf

import "fmt"

// Class is one equivalence class of primitive forms of discriminant Δ,
// carrying its topograph feature (a well if Δ < 0, a river cycle if Δ > 0).
type Class struct {
	Rep       Form
	Well      *Well       // non-nil iff Δ < 0
	Cycle     *RiverCycle // non-nil iff Δ > 0
	Ambiguous bool        // topograph has reflectional symmetry
	Genus     []int       // χ-signature of the class
	Principal bool        // represents 1 (the identity of C(Δ))
}

// Classification is the classified class group of one discriminant, with
// genus data attached to each class.
type Classification struct {
	D       int64
	Chars   *CharacterSystem
	Classes []Class
	// GenusInjective reports whether the genus map is injective, i.e. one
	// class per genus: H(Δ) = 2^(μ−1). This is equivalent to every primitive
	// topograph of discriminant Δ having reflectional symmetry, and it is
	// what makes genus congruence conditions exact rather than necessary.
	GenusInjective bool
}

func (c *Classification) H() int { return len(c.Classes) }

// PrincipalClass returns the class of x² + ny² (or x² − ny²).
func (c *Classification) PrincipalClass() *Class {
	for i := range c.Classes {
		if c.Classes[i].Principal {
			return &c.Classes[i]
		}
	}
	return nil
}

// AmbiguousCount returns the number of reflection-symmetric classes, which
// always equals the number of genera 2^(μ−1) (a class equals its own inverse
// exactly when its topograph is mirror-symmetric).
func (c *Classification) AmbiguousCount() int {
	n := 0
	for _, cl := range c.Classes {
		if cl.Ambiguous {
			n++
		}
	}
	return n
}

// Classify enumerates the equivalence classes of primitive forms of a
// non-square discriminant Δ (wells for Δ < 0, river cycles for Δ > 0) and
// decorates each class with its genus character signature.
func Classify(D int64) (*Classification, error) {
	chars, err := NewCharacterSystem(D)
	if err != nil {
		return nil, err
	}
	result := &Classification{D: D, Chars: chars}

	if D < 0 {
		wells, err := EnumerateWells(D)
		if err != nil {
			return nil, err
		}
		for i := range wells {
			w := wells[i]
			cl := Class{
				Rep:       w.Form,
				Well:      &w,
				Ambiguous: w.Ambiguous(),
				Principal: w.Triple[0] == 1 || w.Triple[1] == 1,
			}
			result.Classes = append(result.Classes, cl)
		}
	} else {
		cycles, err := RiverCycles(D)
		if err != nil {
			return nil, err
		}
		for i := range cycles {
			cy := cycles[i]
			principal := false
			for _, s := range cy.Segments {
				if s.A == 1 {
					principal = true
					break
				}
			}
			cl := Class{
				Rep:       cy.Representative(),
				Cycle:     &cy,
				Ambiguous: cy.Ambiguous(),
				Principal: principal,
			}
			result.Classes = append(result.Classes, cl)
		}
	}

	for i := range result.Classes {
		q, err := RepresentedCoprimeValue(result.Classes[i].Rep, D)
		if err != nil {
			return nil, err
		}
		sig, err := chars.Signature(q)
		if err != nil {
			return nil, err
		}
		result.Classes[i].Genus = sig
	}

	result.GenusInjective = result.H() == chars.NumGenera()
	return result, nil
}

// RepresentedCoprimeValue finds a positive value q = f(x, y) with primitive
// (x, y) and gcd(q, Δ) = 1; the character signature of any such q is the
// genus of the class of f. Small primitive vectors are scanned in expanding
// shells — a coprime positive value always exists on a primitive topograph
// and in practice appears within a tiny radius.
func RepresentedCoprimeValue(f Form, D int64) (int64, error) {
	for radius := int64(1); radius <= 64; radius *= 2 {
		for x := int64(0); x <= radius; x++ {
			for y := -radius; y <= radius; y++ {
				if (x == 0 && y != 1) || Gcd(x, y) != 1 {
					continue
				}
				q := f.Eval(x, y)
				if q > 0 && Gcd(q, D) == 1 {
					return q, nil
				}
			}
		}
	}
	return 0, fmt.Errorf("no represented value coprime to Δ=%d found for %s", D, f)
}
