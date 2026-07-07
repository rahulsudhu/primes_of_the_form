package qf

import (
	"fmt"
	"strings"
)

// TwoAdicKind names the 2-adic part of the genus character system
// χ : (Z/ΔZ)× → {±1}^μ. Which of χ₋₁, χ₂, χ₋₂ apply is determined by
// Δ mod 16 and mod 32 (χ₋₂ = χ₋₁·χ₂ is omitted when both already appear).
type TwoAdicKind int

const (
	TwoNone      TwoAdicKind = iota // Δ ≡ 1 (mod 4) or Δ ≡ 4 (mod 16)
	TwoChiMinus1                    // Δ ≡ 12 (mod 16) or Δ ≡ 16 (mod 32): χ₋₁
	TwoChi2                         // Δ ≡ 8 (mod 32): χ₂
	TwoChiMinus2                    // Δ ≡ 24 (mod 32): χ₋₂
	TwoChiBoth                      // Δ ≡ 0 (mod 32): χ₋₁ and χ₂
)

// CharacterSystem packages the genus characters of a non-square discriminant.
type CharacterSystem struct {
	D         int64
	Two       TwoAdicKind
	OddPrimes []int64 // p₁ < ... < p_r, the distinct odd primes dividing Δ
	Mu        int     // μ: number of characters; #genera = 2^(μ−1)
}

// NewCharacterSystem builds the character system for a valid non-square
// discriminant Δ (≡ 0 or 1 mod 4).
func NewCharacterSystem(D int64) (*CharacterSystem, error) {
	if Mod(D, 4) > 1 {
		return nil, fmt.Errorf("invalid discriminant %d: must be 0 or 1 mod 4", D)
	}
	if _, square := SquareRoot(D); square {
		return nil, fmt.Errorf("square discriminant %d has no genus theory", D)
	}

	cs := &CharacterSystem{D: D, OddPrimes: OddPrimeDivisors(D)}
	switch {
	case Mod(D, 4) == 1:
		cs.Two = TwoNone
	case Mod(D, 16) == 4:
		cs.Two = TwoNone
	case Mod(D, 16) == 12, Mod(D, 32) == 16:
		cs.Two = TwoChiMinus1
	case Mod(D, 32) == 8:
		cs.Two = TwoChi2
	case Mod(D, 32) == 24:
		cs.Two = TwoChiMinus2
	default: // Δ ≡ 0 (mod 32)
		cs.Two = TwoChiBoth
	}
	cs.Mu = len(cs.OddPrimes) + map[TwoAdicKind]int{
		TwoNone: 0, TwoChiMinus1: 1, TwoChi2: 1, TwoChiMinus2: 1, TwoChiBoth: 2,
	}[cs.Two]
	return cs, nil
}

// TwoAdicModulus is the 2-part of the conductor: 1, 4 or 8.
func (cs *CharacterSystem) TwoAdicModulus() int64 {
	switch cs.Two {
	case TwoNone:
		return 1
	case TwoChiMinus1:
		return 4
	default:
		return 8
	}
}

// Modulus is the conductor m of the character system: congruence classes of
// represented odd primes p ∤ Δ live modulo m (a divisor of 4|Δ|, often much
// smaller than |Δ| itself — e.g. m = 8 for Δ = ±32).
func (cs *CharacterSystem) Modulus() int64 {
	m := cs.TwoAdicModulus()
	for _, p := range cs.OddPrimes {
		m *= p
	}
	return m
}

// Labels returns the character names in signature order, e.g. ["χ₋₁", "χ₅"].
func (cs *CharacterSystem) Labels() []string {
	var labels []string
	switch cs.Two {
	case TwoChiMinus1:
		labels = append(labels, "χ₋₁")
	case TwoChi2:
		labels = append(labels, "χ₂")
	case TwoChiMinus2:
		labels = append(labels, "χ₋₂")
	case TwoChiBoth:
		labels = append(labels, "χ₋₁", "χ₂")
	}
	for _, p := range cs.OddPrimes {
		labels = append(labels, "χ"+subscript(p))
	}
	return labels
}

func subscript(n int64) string {
	digits := []rune("₀₁₂₃₄₅₆₇₈₉")
	s := fmt.Sprintf("%d", n)
	var b strings.Builder
	for _, r := range s {
		b.WriteRune(digits[r-'0'])
	}
	return b.String()
}

// chiMinus1(q) = (−1/q): +1 iff q ≡ 1 (mod 4).
func chiMinus1(q int64) int {
	if Mod(q, 4) == 1 {
		return 1
	}
	return -1
}

// chi2(q) = (2/q): +1 iff q ≡ ±1 (mod 8).
func chi2(q int64) int {
	if r := Mod(q, 8); r == 1 || r == 7 {
		return 1
	}
	return -1
}

// chiMinus2(q) = (−2/q): +1 iff q ≡ 1, 3 (mod 8).
func chiMinus2(q int64) int {
	if r := Mod(q, 8); r == 1 || r == 3 {
		return 1
	}
	return -1
}

// Signature evaluates χ(q) ∈ {±1}^μ for q coprime to Δ.
func (cs *CharacterSystem) Signature(q int64) ([]int, error) {
	if Gcd(q, cs.D) != 1 {
		return nil, fmt.Errorf("χ(%d) undefined: not coprime to Δ = %d", q, cs.D)
	}
	sig := make([]int, 0, cs.Mu)
	switch cs.Two {
	case TwoChiMinus1:
		sig = append(sig, chiMinus1(q))
	case TwoChi2:
		sig = append(sig, chi2(q))
	case TwoChiMinus2:
		sig = append(sig, chiMinus2(q))
	case TwoChiBoth:
		sig = append(sig, chiMinus1(q), chi2(q))
	}
	for _, p := range cs.OddPrimes {
		sig = append(sig, Legendre(q, p))
	}
	return sig, nil
}

// PrincipalSignature is χ of the principal genus: all +1 (the principal
// class represents 1, and χ(1) = (1, ..., 1)).
func (cs *CharacterSystem) PrincipalSignature() []int {
	sig := make([]int, cs.Mu)
	for i := range sig {
		sig[i] = 1
	}
	return sig
}

// NumGenera returns 2^(μ−1): the image of the genus map inside {±1}^μ always
// has exactly this size (it is index 2, cut out by the condition (Δ/q) = 1).
func (cs *CharacterSystem) NumGenera() int {
	return 1 << (cs.Mu - 1)
}

// SignatureString formats a signature like "+1 −1 +1".
func SignatureString(sig []int) string {
	parts := make([]string, len(sig))
	for i, s := range sig {
		if s > 0 {
			parts[i] = "+1"
		} else {
			parts[i] = "−1"
		}
	}
	return strings.Join(parts, " ")
}
