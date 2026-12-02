package qf

import (
	"encoding/json"
	"testing"
)

func TestTopographGraphKindsAndReferences(t *testing.T) {
	tests := []struct {
		n    int64
		kind string
	}{
		{5, "well"},
		{-5, "river"},
		{-4, "lake"},
	}
	for _, tt := range tests {
		g, err := BuildTopographGraph(Principal(tt.n), tt.kind, 3)
		if err != nil {
			t.Fatalf("n=%d: %v", tt.n, err)
		}
		if len(g.Nodes) == 0 || len(g.Edges) == 0 {
			t.Fatalf("n=%d: empty graph", tt.n)
		}
		nodes := map[string]bool{}
		for _, n := range g.Nodes {
			nodes[n.ID] = true
		}
		for _, e := range g.Edges {
			if !nodes[e.Source] || !nodes[e.Target] {
				t.Fatalf("n=%d: dangling edge %#v", tt.n, e)
			}
		}
		if tt.kind == "river" && len(g.Features.RiverEdges) == 0 {
			t.Errorf("n=%d: river has no highlighted edges", tt.n)
		}
		if tt.kind == "lake" && len(g.Features.LakeNodes) == 0 {
			t.Errorf("n=%d: lake has no zero nodes", tt.n)
		}
	}
}

func TestTopographGraphDeterministic(t *testing.T) {
	a, _ := BuildTopographGraph(Principal(-5), "river", 3)
	b, _ := BuildTopographGraph(Principal(-5), "river", 3)
	aj, _ := json.Marshal(a)
	bj, _ := json.Marshal(b)
	if string(aj) != string(bj) {
		t.Fatal("graph export is not deterministic")
	}
}

func TestTopographGraphDepthLimits(t *testing.T) {
	if _, err := BuildTopographGraph(Principal(5), "well", MaxGraphDepth+1); err == nil {
		t.Fatal("expected graph depth validation error")
	}
}
