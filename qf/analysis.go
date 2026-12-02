package qf

import (
	"fmt"
	"strconv"
)

// ResultStatus describes the strength of the final prime classification.
type ResultStatus string

const (
	StatusExact         ResultStatus = "exact"
	StatusNecessaryOnly ResultStatus = "necessary_only"
	StatusNotApplicable ResultStatus = "not_applicable"
)

// StructuredStep is one machine-readable stage of Algorithm 39.
type StructuredStep struct {
	Number  int            `json:"number"`
	Key     string         `json:"key"`
	Title   string         `json:"title"`
	Summary string         `json:"summary"`
	Details map[string]any `json:"details,omitempty"`
}

// LakeAnalysis describes a factorable square-discriminant form. Genus
// classification does not apply, but its zero regions can still be explored.
type LakeAnalysis struct {
	Root        int64  `json:"root"`
	LeftFactor  string `json:"leftFactor"`
	RightFactor string `json:"rightFactor"`
	Explanation string `json:"explanation"`
}

// CongruenceDetail contains the complete, JSON-safe congruence computation.
type CongruenceDetail struct {
	Status           ResultStatus `json:"status"`
	Modulus          int64        `json:"modulus,omitempty"`
	Residues         []int64      `json:"residues,omitempty"`
	Count            string       `json:"count,omitempty"`
	Enumerated       bool         `json:"enumerated"`
	EnumerationCap   int64        `json:"enumerationCap,omitempty"`
	TargetSignature  []int        `json:"targetSignature,omitempty"`
	CharacterLabels  []string     `json:"characterLabels,omitempty"`
	LocalConstraints []Constraint `json:"localConstraints,omitempty"`
	Reason           string       `json:"reason"`
}

// DetailedAnalysis is a structured account of the complete computation.
// Result is nil for lake topographs, where the congruence algorithm does not
// apply and Lake contains the factorization instead.
type DetailedAnalysis struct {
	N            int64            `json:"n"`
	Form         Form             `json:"form"`
	D            int64            `json:"discriminant"`
	TopologyKind string           `json:"topologyKind"`
	Steps        []StructuredStep `json:"steps"`
	Result       *Result          `json:"-"`
	Congruence   CongruenceDetail `json:"congruence"`
	Lake         *LakeAnalysis    `json:"lake,omitempty"`
}

// AnalyzeDetailed runs the prime-classification algorithm and preserves every
// stage in structured form. Square discriminants return a successful lake
// analysis with a not-applicable congruence status.
func AnalyzeDetailed(n int64, opts Options) (*DetailedAnalysis, error) {
	const maxN = int64(1) << 40
	if n < -maxN || n > maxN {
		return nil, fmt.Errorf("|n| too large (max %d)", maxN)
	}

	f := Principal(n)
	D := f.Discriminant()
	a := &DetailedAnalysis{N: n, Form: f, D: D}

	if root, square := SquareRoot(D); square {
		k := root / 2
		a.TopologyKind = "lake"
		left, right := "x", "x"
		if k != 0 {
			left = "x - " + strconv.FormatInt(k, 10) + "y"
			right = "x + " + strconv.FormatInt(k, 10) + "y"
		}
		a.Lake = &LakeAnalysis{
			Root:        root,
			LeftFactor:  left,
			RightFactor: right,
			Explanation: "The discriminant is a square, so the form factors and genus classification is not applicable.",
		}
		a.Steps = []StructuredStep{{
			Number:  1,
			Key:     "discriminant",
			Title:   "Discriminant and factorization",
			Summary: fmt.Sprintf("Δ = %d is a perfect square; the topograph has lakes.", D),
			Details: map[string]any{"isPerfectSquare": true, "root": root, "leftFactor": left, "rightFactor": right},
		}}
		a.Congruence = CongruenceDetail{
			Status:     StatusNotApplicable,
			Enumerated: false,
			Reason:     "Square-discriminant forms factor; class-group congruences do not apply.",
		}
		return a, nil
	}

	result, err := Run(n, opts)
	if err != nil {
		return nil, err
	}
	a.Result = result
	if D < 0 {
		a.TopologyKind = "well"
	} else {
		a.TopologyKind = "river"
	}

	classification := result.Classification
	sig := classification.Chars.PrincipalSignature()
	constraints, err := classification.Chars.LocalConstraints(sig)
	if err != nil {
		return nil, err
	}
	status := StatusNecessaryOnly
	if result.Exact {
		status = StatusExact
	}
	a.Congruence = CongruenceDetail{
		Status:           status,
		Modulus:          result.Modulus,
		Residues:         result.Classes,
		Count:            result.Count.String(),
		Enumerated:       result.Classes != nil,
		EnumerationCap:   opts.MaxClasses,
		TargetSignature:  sig,
		CharacterLabels:  classification.Chars.Labels(),
		LocalConstraints: constraints,
		Reason:           congruenceReason(result.Exact),
	}

	kindDescription := "wells (positive definite)"
	if D > 0 {
		kindDescription = "periodic rivers (indefinite)"
	}
	structuredSpecials := make([]map[string]any, 0, len(result.SpecialPrimes))
	for _, special := range result.SpecialPrimes {
		item := map[string]any{"prime": special.P, "represented": special.Represented}
		if special.Represented {
			item["witness"] = map[string]string{"x": special.Witness.X.String(), "y": special.Witness.Y.String()}
		}
		structuredSpecials = append(structuredSpecials, item)
	}
	a.Steps = []StructuredStep{
		{Number: 1, Key: "discriminant", Title: "Discriminant", Summary: fmt.Sprintf("Δ = %d is not a perfect square.", D), Details: map[string]any{"isPerfectSquare": false}},
		{Number: 2, Key: "classification", Title: "Classify topographs", Summary: fmt.Sprintf("Found %d class(es) using %s.", classification.H(), kindDescription), Details: map[string]any{"classNumber": classification.H(), "topology": a.TopologyKind}},
		{Number: 3, Key: "exactness", Title: "Test genus injectivity", Summary: congruenceReason(result.Exact), Details: map[string]any{"ambiguousClasses": classification.AmbiguousCount(), "genera": classification.Chars.NumGenera(), "genusInjective": result.Exact}},
		{Number: 4, Key: "special_primes", Title: "Check special primes", Summary: fmt.Sprintf("Checked %d prime(s) directly on the topograph.", len(result.SpecialPrimes)), Details: map[string]any{"specialPrimes": structuredSpecials}},
		{Number: 5, Key: "target_genus", Title: "Identify the principal genus", Summary: fmt.Sprintf("χ(1) = (%s).", SignatureString(sig)), Details: map[string]any{"labels": classification.Chars.Labels(), "signature": sig}},
		{Number: 6, Key: "crt", Title: "Combine local congruences", Summary: fmt.Sprintf("%s residue class(es) modulo %d.", result.Count, result.Modulus), Details: map[string]any{"constraints": constraints, "enumerated": result.Classes != nil}},
	}
	return a, nil
}

func congruenceReason(exact bool) string {
	if exact {
		return "The genus map is injective, so the congruence classes are exact."
	}
	return "Several form classes share a genus, so the congruence classes are necessary but not sufficient."
}
