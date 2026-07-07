package qf

import "testing"

func TestDiscriminant(t *testing.T) {
	cases := []struct {
		f    Form
		want int64
	}{
		{Form{1, 0, 5}, -20},   // x²+5y²
		{Form{2, 2, 3}, -20},   // 2x²+2xy+3y²
		{Form{1, -2, 3}, -8},   // Example 8
		{Form{1, 0, -5}, 20},   // x²−5y²
		{Form{5, 1, -11}, 221}, // Example 13
		{Form{1, -1, -1}, 5},   // Example 2
		{Form{4, 1, 12}, -191}, // Example 25
		{Form{Principal(14).A, 0, 14}, -56},
	}
	for _, c := range cases {
		if got := c.f.Discriminant(); got != c.want {
			t.Errorf("Discriminant(%v) = %d, want %d", c.f, got, c.want)
		}
	}
}

func TestEval(t *testing.T) {
	f := Form{1, -1, -1} // Example 2: f(1,0)=1, f(0,1)=−1, f(1,1)=−1, f(1,−1)=1
	cases := []struct{ x, y, want int64 }{
		{1, 0, 1}, {0, 1, -1}, {1, 1, -1}, {1, -1, 1},
	}
	for _, c := range cases {
		if got := f.Eval(c.x, c.y); got != c.want {
			t.Errorf("f(%d,%d) = %d, want %d", c.x, c.y, got, c.want)
		}
	}
}

func TestIsPrimitive(t *testing.T) {
	if !(Form{2, 2, 3}).IsPrimitive() {
		t.Error("2x²+2xy+3y² is primitive")
	}
	if (Form{2, 2, -2}).IsPrimitive() {
		t.Error("2x²+2xy−2y² is not primitive")
	}
	if !Principal(14).IsPrimitive() {
		t.Error("x²+14y² is primitive")
	}
}

func TestString(t *testing.T) {
	cases := map[string]Form{
		"x² + 5y²":        {1, 0, 5},
		"2x² + 2xy + 3y²": {2, 2, 3},
		"x² - 5y²":        {1, 0, -5},
		"x² - 2xy + 3y²":  {1, -2, 3},
		"5x² + xy - 11y²": {5, 1, -11},
		"x²":              {1, 0, 0},
	}
	for want, f := range cases {
		if got := f.String(); got != want {
			t.Errorf("String(%+v) = %q, want %q", f, got, want)
		}
	}
}
