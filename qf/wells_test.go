package qf

import "testing"

// classNumbersNegative transcribes the paper's Section 11 table of class
// groups for −300 ≤ Δ ≤ −3: H(Δ) = number of primitive positive definite
// classes.
var classNumbersNegative = map[int64]int{
	-3: 1, -4: 1, -7: 1, -8: 1, -11: 1, -12: 1, -15: 2, -16: 1, -19: 1, -20: 2,
	-23: 3, -24: 2, -27: 1, -28: 1, -31: 3, -32: 2, -35: 2, -36: 2, -39: 4, -40: 2,
	-43: 1, -44: 3, -47: 5, -48: 2, -51: 2, -52: 2, -55: 4, -56: 4, -59: 3, -60: 2,
	-63: 4, -64: 2, -67: 1, -68: 4, -71: 7, -72: 2, -75: 2, -76: 3, -79: 5, -80: 4,
	-83: 3, -84: 4, -87: 6, -88: 2, -91: 2, -92: 3, -95: 8, -96: 4, -99: 2, -100: 2,
	-103: 5, -104: 6, -107: 3, -108: 3, -111: 8, -112: 2, -115: 2, -116: 6, -119: 10, -120: 4,
	-123: 2, -124: 3, -127: 5, -128: 4, -131: 5, -132: 4, -135: 6, -136: 4, -139: 3, -140: 6,
	-143: 10, -144: 4, -147: 2, -148: 2, -151: 7, -152: 6, -155: 4, -156: 4, -159: 10, -160: 4,
	-163: 1, -164: 8, -167: 11, -168: 4, -171: 4, -172: 3, -175: 6, -176: 6, -179: 5, -180: 4,
	-183: 8, -184: 4, -187: 2, -188: 5, -191: 13, -192: 4, -195: 4, -196: 4, -199: 9, -200: 6,
	-203: 4, -204: 6, -207: 6, -208: 4, -211: 3, -212: 6, -215: 14, -216: 6, -219: 4, -220: 4,
	-223: 7, -224: 8, -227: 5, -228: 4, -231: 12, -232: 2, -235: 2, -236: 9, -239: 15, -240: 4,
	-243: 3, -244: 6, -247: 6, -248: 8, -251: 7, -252: 4, -255: 12, -256: 4, -259: 4, -260: 8,
	-263: 13, -264: 8, -267: 2, -268: 3, -271: 11, -272: 8, -275: 4, -276: 8, -279: 12, -280: 4,
	-283: 3, -284: 7, -287: 14, -288: 4, -291: 4, -292: 4, -295: 8, -296: 10, -299: 8, -300: 6,
}

func wellForms(t *testing.T, D int64) map[string]bool {
	t.Helper()
	wells, err := EnumerateWells(D)
	if err != nil {
		t.Fatalf("EnumerateWells(%d): %v", D, err)
	}
	forms := map[string]bool{}
	for _, w := range wells {
		forms[w.Form.String()] = true
	}
	return forms
}

// Example 18: Δ = −20 has exactly x²+5y² and 2x²+2xy+3y².
func TestEnumerateWellsExample18(t *testing.T) {
	forms := wellForms(t, -20)
	want := []string{"x² + 5y²", "2x² + 2xy + 3y²"}
	if len(forms) != len(want) {
		t.Fatalf("Δ=−20: got %v, want %v", forms, want)
	}
	for _, f := range want {
		if !forms[f] {
			t.Errorf("Δ=−20 missing class %s", f)
		}
	}
}

// Example 19: Δ = −32 has x²+8y² and 3x²+2xy+3y² (2x²+4y² is imprimitive).
func TestEnumerateWellsExample19(t *testing.T) {
	forms := wellForms(t, -32)
	want := []string{"x² + 8y²", "3x² + 2xy + 3y²"}
	if len(forms) != len(want) {
		t.Fatalf("Δ=−32: got %v, want %v", forms, want)
	}
	for _, f := range want {
		if !forms[f] {
			t.Errorf("Δ=−32 missing class %s", f)
		}
	}
}

// Example 26: Δ = −188 has exactly 5 classes; the mirror pairs
// (3,2,16)/(16,2,3) and (7,6,8)/(8,6,7) are inequivalent.
func TestEnumerateWellsExample26(t *testing.T) {
	forms := wellForms(t, -188)
	want := []string{
		"x² + 47y²",
		"3x² + 2xy + 16y²",
		"7x² + 6xy + 8y²",
		"8x² + 6xy + 7y²",
		"16x² + 2xy + 3y²",
	}
	if len(forms) != len(want) {
		t.Fatalf("Δ=−188: got %d classes %v, want %d", len(forms), forms, len(want))
	}
	for _, f := range want {
		if !forms[f] {
			t.Errorf("Δ=−188 missing class %s", f)
		}
	}
}

// Example 29: Δ = −56 has 4 classes.
func TestEnumerateWellsExample29(t *testing.T) {
	forms := wellForms(t, -56)
	want := []string{"x² + 14y²", "2x² + 7y²", "3x² + 2xy + 5y²", "5x² + 2xy + 3y²"}
	for _, f := range want {
		if !forms[f] {
			t.Errorf("Δ=−56 missing class %s", f)
		}
	}
	if len(forms) != len(want) {
		t.Errorf("Δ=−56: got %d classes, want %d", len(forms), len(want))
	}
}

// The full table from Section 11.
func TestClassNumbersAgainstPaperTable(t *testing.T) {
	for D, want := range classNumbersNegative {
		wells, err := EnumerateWells(D)
		if err != nil {
			t.Fatalf("EnumerateWells(%d): %v", D, err)
		}
		if len(wells) != want {
			t.Errorf("H(%d) = %d, want %d", D, len(wells), want)
		}
	}
}

// Exercise after Example 11 / Section 3 exercise 1: of the discriminant −68
// forms, x²+4xy+21y² (≡ double well {1,17}) and 2x²+10xy+21y² are reflectionally
// symmetric; 3x²+14xy+22y² is not. We verify ambiguity structurally: Δ=−68 has
// H=4 with exactly 2 ambiguous classes.
func TestWellAmbiguity(t *testing.T) {
	wells, _ := EnumerateWells(-68)
	ambiguous := 0
	for _, w := range wells {
		if w.Ambiguous() {
			ambiguous++
		}
	}
	if len(wells) != 4 || ambiguous != 2 {
		t.Errorf("Δ=−68: H=%d ambiguous=%d, want H=4 ambiguous=2", len(wells), ambiguous)
	}

	// Example 44: 3x²+2xy+5y² of Δ=−56 lacks reflectional symmetry,
	// while the double wells x²+14y² and 2x²+7y² have it.
	for _, w := range mustWells(t, -56) {
		wantAmbiguous := w.Double
		if w.Ambiguous() != wantAmbiguous {
			t.Errorf("Δ=−56 %s: Ambiguous=%v, want %v", w.Form, w.Ambiguous(), wantAmbiguous)
		}
	}
}

func mustWells(t *testing.T, D int64) []Well {
	t.Helper()
	wells, err := EnumerateWells(D)
	if err != nil {
		t.Fatal(err)
	}
	return wells
}

func TestEnumerateWellsRejectsBadDiscriminants(t *testing.T) {
	if _, err := EnumerateWells(20); err == nil {
		t.Error("positive Δ should be rejected")
	}
	if _, err := EnumerateWells(-5); err == nil {
		t.Error("Δ ≡ 3 (mod 4) should be rejected")
	}
}
