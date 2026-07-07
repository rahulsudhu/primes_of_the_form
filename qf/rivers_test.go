package qf

import "testing"

// riverTable transcribes the paper's Section 11 table for 5 ≤ Δ ≤ 329:
// n = number of primitive river segments, H = class number.
var riverTable = map[int64]struct{ n, h int }{
	5: {2, 1}, 8: {4, 1}, 12: {6, 2}, 13: {6, 1}, 17: {10, 1},
	20: {8, 1}, 21: {8, 2}, 24: {12, 2}, 28: {14, 2}, 29: {10, 1},
	32: {10, 2}, 33: {20, 2}, 37: {14, 1}, 40: {20, 2}, 41: {22, 1},
	44: {18, 2}, 45: {12, 2}, 48: {16, 2}, 52: {20, 1}, 53: {14, 1},
	56: {20, 2}, 57: {32, 2}, 60: {24, 4}, 61: {22, 1}, 65: {32, 2},
	68: {16, 1}, 69: {20, 2}, 72: {24, 2}, 73: {42, 1}, 76: {34, 2},
	77: {16, 2}, 80: {20, 2}, 84: {28, 2}, 85: {28, 2}, 88: {36, 2},
	89: {42, 1}, 92: {26, 2}, 93: {24, 2}, 96: {28, 4}, 97: {54, 1},
	101: {22, 1}, 104: {32, 2}, 105: {52, 4}, 108: {30, 2}, 109: {34, 1},
	112: {36, 2}, 113: {46, 1}, 116: {32, 1}, 117: {20, 2}, 120: {40, 4},
	124: {50, 2}, 125: {22, 1}, 128: {26, 2}, 129: {64, 2}, 132: {28, 2},
	133: {36, 2}, 136: {52, 4}, 137: {54, 1}, 140: {36, 4}, 141: {36, 2},
	145: {76, 4}, 148: {48, 3}, 149: {30, 1}, 152: {36, 2}, 153: {56, 2},
	156: {52, 4}, 157: {38, 1}, 160: {48, 4}, 161: {64, 2}, 164: {32, 1},
	165: {36, 4}, 168: {48, 4}, 172: {58, 2}, 173: {26, 1}, 176: {40, 2},
	177: {76, 2}, 180: {40, 2}, 181: {50, 1}, 184: {68, 2}, 185: {68, 2},
	188: {38, 2}, 189: {36, 2}, 192: {40, 4}, 193: {94, 1}, 197: {30, 1},
	200: {44, 2}, 201: {88, 2}, 204: {64, 4}, 205: {52, 4}, 208: {52, 2},
	209: {76, 2}, 212: {44, 1}, 213: {36, 2}, 216: {52, 2}, 217: {100, 2},
	220: {72, 4}, 221: {40, 4}, 224: {48, 4}, 228: {44, 2}, 229: {58, 3},
	232: {72, 2}, 233: {78, 1}, 236: {54, 2}, 237: {40, 2}, 240: {56, 4},
	241: {118, 1}, 244: {72, 1}, 245: {36, 2}, 248: {44, 2}, 249: {108, 2},
	252: {48, 4}, 253: {56, 2}, 257: {78, 3}, 260: {44, 2}, 261: {48, 2},
	264: {72, 4}, 265: {120, 2}, 268: {82, 2}, 269: {42, 1}, 272: {40, 2},
	273: {100, 4}, 276: {68, 2}, 277: {58, 1}, 280: {88, 4}, 281: {98, 1},
	284: {66, 2}, 285: {48, 4}, 288: {52, 4}, 292: {60, 1}, 293: {34, 1},
	296: {68, 2}, 297: {88, 2}, 300: {64, 4}, 301: {72, 2}, 304: {80, 2},
	305: {100, 4}, 308: {52, 2}, 309: {64, 2}, 312: {72, 4}, 313: {130, 1},
	316: {102, 6}, 317: {42, 1}, 320: {48, 4}, 321: {124, 6}, 325: {60, 2},
	328: {88, 4}, 329: {108, 2},
}

// Example 16: the Δ = 20 principal river has period 8 and contains (1, 0, −5).
func TestFollowRiverExample16(t *testing.T) {
	cycle := Follow(Segment{A: 1, H: 0, B: -5})
	if len(cycle.Segments) != 8 {
		t.Fatalf("Δ=20 principal river period = %d, want 8", len(cycle.Segments))
	}
	// The imprimitive short river alternates between two segments.
	short := Follow(Segment{A: 2, H: 2, B: -2})
	if len(short.Segments) != 2 {
		t.Errorf("Δ=20 short river period = %d, want 2", len(short.Segments))
	}
}

// Example 17: Δ = 32 splits into rivers of x²−8y², 2x²−4y² (imprimitive),
// and 8x²−y². Primitive classification keeps two.
func TestRiverCyclesExample17(t *testing.T) {
	cycles, err := RiverCycles(32)
	if err != nil {
		t.Fatal(err)
	}
	if len(cycles) != 2 {
		t.Fatalf("H(32) = %d, want 2", len(cycles))
	}
	reps := map[string]bool{}
	for _, c := range cycles {
		reps[c.Representative().String()] = true
	}
	for _, want := range []string{"x² - 8y²", "8x² - y²"} {
		if !reps[want] {
			t.Errorf("Δ=32 missing class %s (got %v)", want, reps)
		}
	}
}

// Example 13 / Section 3 exercise 2: of the Δ = 221 forms, 5x²+xy−11y² and
// 11x²−xy−5y² are inequivalent (mirror classes), while each is equivalent to
// the mirror-of-the-other.
func TestRiverEquivalenceDelta221(t *testing.T) {
	f1 := Follow(Segment{5, 1, -11})
	f2 := Follow(Segment{11, -1, -5})
	f3 := Follow(Segment{5, -1, -11})
	f4 := Follow(Segment{11, 1, -5})
	if f1.Key() == f2.Key() {
		t.Error("f1 and f2 should be inequivalent")
	}
	if f1.Key() != f4.Key() {
		t.Error("f1 and f4 should be equivalent")
	}
	if f2.Key() != f3.Key() {
		t.Error("f2 and f3 should be equivalent")
	}
}

// Full Section 11 positive table: primitive segment counts and class numbers.
func TestRiverTableAgainstPaper(t *testing.T) {
	for D, want := range riverTable {
		segments, err := EnumerateRiverSegments(D)
		if err != nil {
			t.Fatalf("EnumerateRiverSegments(%d): %v", D, err)
		}
		if len(segments) != want.n {
			t.Errorf("Δ=%d: %d primitive segments, want %d", D, len(segments), want.n)
		}
		cycles, err := RiverCycles(D)
		if err != nil {
			t.Fatal(err)
		}
		if len(cycles) != want.h {
			t.Errorf("H(%d) = %d, want %d", D, len(cycles), want.h)
		}
		// Every segment must appear in exactly one cycle.
		total := 0
		for _, c := range cycles {
			total += len(c.Segments)
		}
		if total != want.n {
			t.Errorf("Δ=%d: cycles cover %d segments, want %d", D, total, want.n)
		}
	}
}

// Δ = 221 = 13·17 has H = 4 ≅ Z/4Z: exactly the identity and the order-2
// class are ambiguous, and #ambiguous = 2^(μ−1) = 2.
func TestRiverAmbiguity(t *testing.T) {
	cycles, _ := RiverCycles(221)
	ambiguous := 0
	for _, c := range cycles {
		if c.Ambiguous() {
			ambiguous++
		}
	}
	if ambiguous != 2 {
		t.Errorf("Δ=221: %d ambiguous classes, want 2", ambiguous)
	}

	// Δ = 20: the single primitive class (principal) is ambiguous.
	cycles, _ = RiverCycles(20)
	if len(cycles) != 1 || !cycles[0].Ambiguous() {
		t.Error("Δ=20: principal river should be ambiguous")
	}
}

func TestRiverRejectsBadDiscriminants(t *testing.T) {
	if _, err := EnumerateRiverSegments(-20); err == nil {
		t.Error("negative Δ should be rejected")
	}
	if _, err := EnumerateRiverSegments(16); err == nil {
		t.Error("square Δ should be rejected (lakes)")
	}
	if _, err := EnumerateRiverSegments(7); err == nil {
		t.Error("Δ ≡ 3 (mod 4) should be rejected")
	}
}
