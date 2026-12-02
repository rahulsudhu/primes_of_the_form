package qf

import (
	"fmt"
	"math/big"
	"sort"
)

const (
	DefaultGraphDepth = 3
	MaxGraphDepth     = 8
	MaxGraphNodes     = 1500
)

// GraphPoint is a deterministic initial position for a graph renderer.
type GraphPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// GraphNode represents a topograph region, identified by its lax vector.
// Integer values and coordinates are strings so the JSON contract remains
// exact even when Pell solutions exceed JavaScript's integer range.
type GraphNode struct {
	ID       string     `json:"id"`
	VectorX  string     `json:"vectorX"`
	VectorY  string     `json:"vectorY"`
	Value    string     `json:"value"`
	Sign     string     `json:"sign"`
	Depth    int        `json:"depth"`
	Position GraphPoint `json:"position"`
	Tags     []string   `json:"tags,omitempty"`
}

// GraphEdge joins adjacent regions. Label is the polar bilinear value, the
// edge label read from the corresponding oriented quadratic form.
type GraphEdge struct {
	ID     string   `json:"id"`
	Source string   `json:"source"`
	Target string   `json:"target"`
	Label  string   `json:"label"`
	Tags   []string `json:"tags,omitempty"`
}

// GraphFeatures references semantically important normalized elements.
type GraphFeatures struct {
	WellNodes     []string `json:"wellNodes,omitempty"`
	RiverEdges    []string `json:"riverEdges,omitempty"`
	LakeNodes     []string `json:"lakeNodes,omitempty"`
	ShoreEdges    []string `json:"shoreEdges,omitempty"`
	FrontierNodes []string `json:"frontierNodes,omitempty"`
}

// TopographGraph is a bounded patch of the otherwise infinite topograph.
type TopographGraph struct {
	Kind      string        `json:"kind"`
	Depth     int           `json:"depth"`
	Truncated bool          `json:"truncated"`
	Nodes     []GraphNode   `json:"nodes"`
	Edges     []GraphEdge   `json:"edges"`
	Features  GraphFeatures `json:"features"`
}

type graphTriangle struct {
	u, w, third Vec
	depth       int
}

// BuildTopographGraph exports a deterministic neighborhood around a form's
// well, river, or lake. Region adjacency is encoded as a normalized graph;
// every topograph vertex appears as a triangle of mutually adjacent regions.
func BuildTopographGraph(f Form, kind string, depth int) (*TopographGraph, error) {
	if depth == 0 {
		depth = DefaultGraphDepth
	}
	if depth < 1 || depth > MaxGraphDepth {
		return nil, fmt.Errorf("graph depth must be between 1 and %d", MaxGraphDepth)
	}
	if kind != "well" && kind != "river" && kind != "lake" {
		return nil, fmt.Errorf("unknown topograph kind %q", kind)
	}

	starts, err := graphStarts(f, kind)
	if err != nil {
		return nil, err
	}
	graph := &TopographGraph{Kind: kind, Depth: depth}
	nodes := map[string]*GraphNode{}
	edges := map[string]*GraphEdge{}
	seenTriangles := map[string]bool{}
	queue := starts

	addNode := func(v Vec, d int) string {
		v = v.normalize()
		id := "r:" + v.key()
		if existing := nodes[id]; existing != nil {
			if d < existing.Depth {
				existing.Depth = d
			}
			return id
		}
		value := f.evalVec(v)
		sign := "zero"
		if value.Sign() > 0 {
			sign = "positive"
		} else if value.Sign() < 0 {
			sign = "negative"
		}
		tags := []string{}
		if sign == "zero" {
			tags = append(tags, "lake")
		}
		nodes[id] = &GraphNode{
			ID: id, VectorX: v.X.String(), VectorY: v.Y.String(),
			Value: value.String(), Sign: sign, Depth: d, Tags: tags,
		}
		return id
	}

	addEdge := func(a, b Vec, d int) {
		aid, bid := addNode(a, d), addNode(b, d)
		source, target := aid, bid
		if source > target {
			source, target = target, source
			a, b = b, a
		}
		id := "e:" + source + "|" + target
		if edges[id] != nil {
			return
		}
		av, bv := f.evalVec(a), f.evalVec(b)
		tags := []string{}
		if av.Sign()*bv.Sign() < 0 {
			tags = append(tags, "river")
		}
		if av.Sign() == 0 || bv.Sign() == 0 {
			tags = append(tags, "shore")
		}
		edges[id] = &GraphEdge{ID: id, Source: source, Target: target, Label: bilinear(f, a, b).String(), Tags: tags}
	}

	for len(queue) > 0 {
		t := queue[0]
		queue = queue[1:]
		key := triangleKey(t.u, t.w, t.third)
		if seenTriangles[key] {
			continue
		}
		seenTriangles[key] = true
		addEdge(t.u, t.w, t.depth)
		addEdge(t.u, t.third, t.depth)
		addEdge(t.w, t.third, t.depth)
		if len(nodes) >= MaxGraphNodes {
			graph.Truncated = true
			break
		}
		if t.depth >= depth {
			continue
		}
		queue = append(queue,
			graphTriangle{t.u, t.w, farVector(t.u, t.w, t.third), t.depth + 1},
			graphTriangle{t.u, t.third, farVector(t.u, t.third, t.w), t.depth + 1},
			graphTriangle{t.w, t.third, farVector(t.w, t.third, t.u), t.depth + 1},
		)
	}

	for _, n := range nodes {
		graph.Nodes = append(graph.Nodes, *n)
		if n.Sign == "zero" {
			graph.Features.LakeNodes = append(graph.Features.LakeNodes, n.ID)
		}
		if n.Depth == depth {
			graph.Features.FrontierNodes = append(graph.Features.FrontierNodes, n.ID)
		}
	}
	for _, e := range edges {
		graph.Edges = append(graph.Edges, *e)
		for _, tag := range e.Tags {
			switch tag {
			case "river":
				graph.Features.RiverEdges = append(graph.Features.RiverEdges, e.ID)
			case "shore":
				graph.Features.ShoreEdges = append(graph.Features.ShoreEdges, e.ID)
			}
		}
	}
	sort.Slice(graph.Nodes, func(i, j int) bool {
		if graph.Nodes[i].Depth != graph.Nodes[j].Depth {
			return graph.Nodes[i].Depth < graph.Nodes[j].Depth
		}
		return graph.Nodes[i].ID < graph.Nodes[j].ID
	})
	sort.Slice(graph.Edges, func(i, j int) bool { return graph.Edges[i].ID < graph.Edges[j].ID })
	sort.Strings(graph.Features.LakeNodes)
	sort.Strings(graph.Features.RiverEdges)
	sort.Strings(graph.Features.ShoreEdges)
	sort.Strings(graph.Features.FrontierNodes)
	assignGraphPositions(graph.Nodes)
	if kind == "well" {
		for _, n := range graph.Nodes {
			if n.Depth == 0 {
				graph.Features.WellNodes = append(graph.Features.WellNodes, n.ID)
			}
		}
	}
	return graph, nil
}

func graphStarts(f Form, kind string) ([]graphTriangle, error) {
	if kind != "lake" {
		return []graphTriangle{{u: vec(1, 0), w: vec(0, 1), third: vec(1, -1)}}, nil
	}
	root, square := SquareRoot(f.Discriminant())
	if !square {
		return nil, fmt.Errorf("lake graph requires a square discriminant")
	}
	k := root / 2
	if k == 0 {
		return []graphTriangle{{u: vec(0, 1), w: vec(1, 0), third: vec(1, 1)}}, nil
	}
	return []graphTriangle{
		{u: vec(k, 1), w: vec(k-1, 1), third: vec(1, 0)},
		{u: vec(-k, 1), w: vec(-k+1, 1), third: vec(1, 0)},
	}, nil
}

func farVector(a, b, previous Vec) Vec {
	return (crossing{u: a, w: b, prev: previous}).farRegion()
}

func triangleKey(vs ...Vec) string {
	keys := make([]string, len(vs))
	for i, v := range vs {
		keys[i] = v.normalize().key()
	}
	sort.Strings(keys)
	return keys[0] + "|" + keys[1] + "|" + keys[2]
}

func bilinear(f Form, u, w Vec) *big.Int {
	uxwx := new(big.Int).Mul(u.X, w.X)
	uywy := new(big.Int).Mul(u.Y, w.Y)
	mixed := new(big.Int).Add(new(big.Int).Mul(u.X, w.Y), new(big.Int).Mul(u.Y, w.X))
	out := new(big.Int).Mul(big.NewInt(2*f.A), uxwx)
	out.Add(out, new(big.Int).Mul(big.NewInt(f.H), mixed))
	out.Add(out, new(big.Int).Mul(big.NewInt(2*f.B), uywy))
	return out
}

func assignGraphPositions(nodes []GraphNode) {
	byDepth := map[int][]int{}
	for i := range nodes {
		byDepth[nodes[i].Depth] = append(byDepth[nodes[i].Depth], i)
	}
	for d, indices := range byDepth {
		for order, index := range indices {
			nodes[index].Position = GraphPoint{
				X: float64(d * 190),
				Y: (float64(order) - float64(len(indices)-1)/2) * 105,
			}
		}
	}
}
