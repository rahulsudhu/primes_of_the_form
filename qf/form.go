package qf

import (
	"fmt"
	"strings"
)

// Form is the binary integral quadratic form  A·x² + H·xy + B·y².
// On the topograph, A = f(1,0) and B = f(0,1) are neighboring region values
// and H labels the edge between them.
type Form struct {
	A int64 `json:"a"`
	H int64 `json:"h"`
	B int64 `json:"b"`
}

// Discriminant returns Δ = H² − 4AB. It is invariant across the topograph.
func (f Form) Discriminant() int64 {
	return f.H*f.H - 4*f.A*f.B
}

// Eval computes f(x, y).
func (f Form) Eval(x, y int64) int64 {
	return f.A*x*x + f.H*x*y + f.B*y*y
}

// IsPrimitive reports whether gcd(A, H, B) = 1. Only primitive forms belong
// to the class group C(Δ).
func (f Form) IsPrimitive() bool {
	return Gcd3(f.A, f.H, f.B) == 1
}

// Mirror returns the reflection A·x² − H·xy + B·y², whose topograph is the
// mirror image. A class is ambiguous iff it is equivalent to its mirror.
func (f Form) Mirror() Form {
	return Form{A: f.A, H: -f.H, B: f.B}
}

// String renders the form in standard notation, e.g. "2x² + 2xy + 3y²".
func (f Form) String() string {
	var parts []string
	appendTerm := func(coef int64, variable string) {
		if coef == 0 {
			return
		}
		sign := "+"
		if coef < 0 {
			sign = "-"
			coef = -coef
		}
		term := variable
		if coef != 1 {
			term = fmt.Sprintf("%d%s", coef, variable)
		}
		if len(parts) == 0 {
			if sign == "-" {
				term = "-" + term
			}
			parts = append(parts, term)
		} else {
			parts = append(parts, sign, term)
		}
	}
	appendTerm(f.A, "x²")
	appendTerm(f.H, "xy")
	appendTerm(f.B, "y²")
	if len(parts) == 0 {
		return "0"
	}
	return strings.Join(parts, " ")
}

// Principal returns x² + n·y², the form the CLI classifies.
func Principal(n int64) Form {
	return Form{A: 1, H: 0, B: n}
}
