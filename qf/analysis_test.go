package qf

import "testing"

func TestAnalyzeDetailedStatuses(t *testing.T) {
	tests := []struct {
		n      int64
		status ResultStatus
		kind   string
		steps  int
	}{
		{5, StatusExact, "well", 6},
		{14, StatusNecessaryOnly, "well", 6},
		{-5, StatusExact, "river", 6},
		{-4, StatusNotApplicable, "lake", 1},
		{0, StatusNotApplicable, "lake", 1},
	}
	for _, tt := range tests {
		a, err := AnalyzeDetailed(tt.n, Options{MaxClasses: 512})
		if err != nil {
			t.Fatalf("AnalyzeDetailed(%d): %v", tt.n, err)
		}
		if a.Congruence.Status != tt.status || a.TopologyKind != tt.kind || len(a.Steps) != tt.steps {
			t.Errorf("n=%d: got status=%s kind=%s steps=%d", tt.n, a.Congruence.Status, a.TopologyKind, len(a.Steps))
		}
	}
}

func TestAnalyzeDetailedLakeFactorization(t *testing.T) {
	a, err := AnalyzeDetailed(-4, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if a.Lake == nil || a.Lake.LeftFactor != "x - 2y" || a.Lake.RightFactor != "x + 2y" {
		t.Fatalf("unexpected lake analysis: %#v", a.Lake)
	}
	if a.Result != nil || a.Congruence.Status != StatusNotApplicable {
		t.Fatal("lake must not have a class-group result")
	}
}

func TestLocalConstraints(t *testing.T) {
	cs, err := NewCharacterSystem(-20)
	if err != nil {
		t.Fatal(err)
	}
	constraints, err := cs.LocalConstraints(cs.PrincipalSignature())
	if err != nil {
		t.Fatal(err)
	}
	if len(constraints) != 2 || constraints[0].M != 4 || constraints[1].M != 5 {
		t.Fatalf("unexpected constraints: %#v", constraints)
	}
}
