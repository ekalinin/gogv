// SPDX-License-Identifier: MIT
// Provenance: observed dot 16.1.0

package layout

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/ekalinin/gogv/internal/dotlang"
	"github.com/ekalinin/gogv/internal/graph"
)

func buildGraph(t *testing.T, src string) *graph.Graph {
	t.Helper()
	f, _, err := dotlang.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	return dotlang.Build(f.Graphs[0])
}

// bigGraph returns a random graph with n nodes, with cycles.
func bigGraph(n int) string {
	r := rand.New(rand.NewPCG(5, 6))
	var b strings.Builder
	b.WriteString("digraph {\n")
	for v := 1; v < n; v++ {
		fmt.Fprintf(&b, "n%d -> n%d;\n", r.IntN(v), v)
		fmt.Fprintf(&b, "n%d -> n%d;\n", r.IntN(n), r.IntN(n))
	}
	b.WriteString("}\n")
	return b.String()
}

func signature(res *Result) string {
	var b strings.Builder
	for _, n := range res.Nodes {
		fmt.Fprintf(&b, "%s %v %v;", n.Node.Name, n.X, n.Y)
	}
	return b.String()
}

// TestParallelLayouts lays out the same graphs from many goroutines; run
// with -race, it also checks that the layout keeps no shared mutable state.
func TestParallelLayouts(t *testing.T) {
	src := bigGraph(60)
	want := signature(must(Layout(context.Background(), buildGraph(t, src))))
	var wg sync.WaitGroup
	errs := make(chan string, 16)
	for range 16 {
		wg.Go(func() {
			res, err := Layout(context.Background(), buildGraph(t, src))
			if err != nil {
				errs <- err.Error()
				return
			}
			if got := signature(res); got != want {
				errs <- "different layout"
			}
		})
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Error(e)
	}
}

func must(res *Result, err error) *Result {
	if err != nil {
		panic(err)
	}
	return res
}

// TestCanceledLayout checks that a canceled context stops a large layout.
func TestCanceledLayout(t *testing.T) {
	g := buildGraph(t, bigGraph(400))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Layout(ctx, g); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func layoutOf(t *testing.T, src string) map[string]NodeResult {
	t.Helper()
	res, err := Layout(context.Background(), buildGraph(t, src))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]NodeResult{}
	for _, n := range res.Nodes {
		out[n.Node.Name] = n
	}
	return out
}

func approx(a, b float64) bool { return a-b < 0.01 && b-a < 0.01 }

// The ranking scenarios of the dot-layout spec.
func TestRankingScenarios(t *testing.T) {
	n := layoutOf(t, "digraph { a -> b -> c; a -> c }")
	if !(n["a"].Y > n["b"].Y && n["b"].Y > n["c"].Y) || !approx(n["a"].Y-n["b"].Y, n["b"].Y-n["c"].Y) {
		t.Errorf("shortest ranking: y %v %v %v", n["a"].Y, n["b"].Y, n["c"].Y)
	}
	n = layoutOf(t, "digraph { a -> b [minlen=2]; c -> d -> e }")
	if !approx(n["a"].Y, n["c"].Y) || !approx(n["b"].Y, n["e"].Y) {
		t.Errorf("minlen=2: a %v, b %v; ranks %v %v %v", n["a"].Y, n["b"].Y, n["c"].Y, n["d"].Y, n["e"].Y)
	}
	for _, src := range []string{"digraph { a -> b [minlen=0] }", "digraph { a -> b [constraint=false] }"} {
		n = layoutOf(t, src)
		if !approx(n["a"].Y, n["b"].Y) {
			t.Errorf("%s: a and b on different ranks", src)
		}
	}
	n = layoutOf(t, "digraph { a -> b -> a }")
	if !(n["a"].Y > n["b"].Y) {
		t.Errorf("cycle: a %v not above b %v", n["a"].Y, n["b"].Y)
	}
}

func TestRankDirectionAndOrder(t *testing.T) {
	n := layoutOf(t, "digraph { rankdir=LR; a -> b }")
	if !(n["b"].X > n["a"].X) || !approx(n["a"].Y, n["b"].Y) {
		t.Errorf("rankdir=LR: a %v,%v b %v,%v", n["a"].X, n["a"].Y, n["b"].X, n["b"].Y)
	}
	n = layoutOf(t, "digraph { a; b; c }")
	if !(n["a"].X < n["b"].X && n["b"].X < n["c"].X) {
		t.Errorf("input order: %v %v %v", n["a"].X, n["b"].X, n["c"].X)
	}
	n = layoutOf(t, "digraph { a; b; c; d; a -> d; b -> c }")
	if (n["a"].X < n["b"].X) != (n["d"].X < n["c"].X) {
		t.Errorf("crossing not removed: a %v b %v c %v d %v", n["a"].X, n["b"].X, n["c"].X, n["d"].X)
	}
	n = layoutOf(t, `digraph { a -> b [label="LLLLLL"]; a -> c; d -> b }`)
	if !(n["a"].X < n["d"].X && n["c"].X < n["b"].X) {
		t.Errorf("orders with the same crossings: a %v d %v, c %v b %v", n["a"].X, n["d"].X, n["c"].X, n["b"].X)
	}
	// The sources in the order of a search from f: b before c.
	n = layoutOf(t, "digraph { f -> g; c -> f; b -> g }")
	if !(n["b"].X < n["f"].X) {
		t.Errorf("sources in search order: b %v f %v", n["b"].X, n["f"].X)
	}
	// Two parents share Cat and Dog. The crossing count alone leaves
	// several orders for their children.
	n = layoutOf(t, "digraph { Animal -> Dog; Animal -> Cat; Animal -> Bird; Dog -> Puppy; Cat -> Kitten; Owner -> Dog; Owner -> Cat }")
	if !(n["Owner"].X < n["Animal"].X && n["Cat"].X < n["Dog"].X && n["Dog"].X < n["Bird"].X) {
		t.Errorf("parents at %v, %v; children at %v, %v, %v", n["Owner"].X, n["Animal"].X, n["Cat"].X, n["Dog"].X, n["Bird"].X)
	}
}

// With a label on the long branch, the reference centers b between the
// two leaves. A heavier branch instead pulls b into line with its leaf.
func TestLeafPositioning(t *testing.T) {
	for _, edges := range []string{
		`a -> b [label="L", minlen=2]; c -> b`,
		`b -> a [label="L", minlen=2]; b -> c`,
	} {
		res, es := edgesOf(t, "digraph { node [shape=rect, label=\"\"]; "+edges+" }")
		n := nodesOf(res)
		if !approx(n["b"].X-n["a"].X, 27) || !approx(n["c"].X-n["b"].X, 27) {
			t.Errorf("%s: a %g, b %g, c %g", edges, n["a"].X, n["b"].X, n["c"].X)
		}
		// The label clears the bend at the edge of c's rank.
		if dx := n["b"].X - es[0].LabelPos.X; math.Abs(dx-13.28) > 0.5 {
			t.Errorf("%s: label %g points left of b, want 13.28", edges, dx)
		}
	}
	n := layoutOf(t, `digraph { a -> b [label="L", minlen=2, weight=10]; c -> b }`)
	if !approx(n["a"].X, n["b"].X) || n["c"].X <= n["b"].X {
		t.Errorf("heavy edge: a %g, b %g, c %g", n["a"].X, n["b"].X, n["c"].X)
	}
}

// With the leaves x and y inside the long branches, the reference
// spreads a and b before centering the pair. Without d the order puts
// the leaves outside and the long branches run straight.
func TestNeighboringSinks(t *testing.T) {
	const graph = `digraph {
		nodesep=0.5; ranksep=0.833333
		node [shape=box, label=""]
		a [width=1]; x; b [width=1]; y; c
		x -> a; y -> b
		c -> a [minlen=2, label="L"]; c -> b [minlen=2, label="R"]
	`
	for _, tc := range []struct {
		extra       string
		left, right float64
		points      int
	}{
		{"d -> c", 23, 22, 7},
		{"nodesep=0.25; d -> c", 27, 32, 7},
		{"", -43, -59, 4},
	} {
		res, _ := edgesOf(t, graph+tc.extra+"}")
		n := nodesOf(res)
		left, right := n["x"].X-n["a"].X, n["b"].X-n["y"].X
		if !approx(left, tc.left) || !approx(right, tc.right) {
			t.Errorf("with %q: offsets %g, %g, want %g, %g", tc.extra, left, right, tc.left, tc.right)
		}
		for _, head := range []string{"a", "b"} {
			if pts := edgeOf(t, res, "c", head).Points; len(pts) != tc.points {
				t.Errorf("with %q: c -> %s has %d control points, want %d", tc.extra, head, len(pts), tc.points)
			}
		}
	}
}

// b -> z runs to the left of the branches from c to i. An incoming
// edge at the fork changes which parts the reference centers first.
func TestBypassPositioning(t *testing.T) {
	const src = `digraph {
		node [shape=box, label=""]
		nodesep=0.277778
		a -> b [minlen=0]
		b [width=1.45]; c [width=1.45]; d [width=1.11111]; e [width=0.33333]
		h [width=1.11111]; f [width=1.676297]; g [width=1.830268]; i [width=2.458333]
		b -> z
		a -> c [label="upper"]
		c -> d -> e
		e -> h [label="a longer"]
		e -> f [label="middle"]
		f -> h
		d -> g -> h
		h -> i -> z
	`
	for _, tc := range []struct {
		incoming string
		c, h     float64
	}{
		{"p -> a", 90, 156},
		{"", 82, 141},
	} {
		n := layoutOf(t, src+tc.incoming+"}")
		c, h := n["c"].X-n["b"].X, n["h"].X-n["b"].X
		if !approx(c, tc.c) || math.Abs(h-tc.h) > 1 {
			t.Errorf("with %q: offsets of c and h from b are %g, %g, want %g, %g", tc.incoming, c, h, tc.c, tc.h)
		}
		if tc.incoming != "" && !approx(n["i"].X-n["b"].X, 145) {
			t.Errorf("offset of i from b is %g, want 145", n["i"].X-n["b"].X)
		}
	}
}

func TestSeparationAndPositioning(t *testing.T) {
	n := layoutOf(t, "digraph { nodesep=1; a; b }")
	if gap := n["b"].X - n["b"].W/2 - (n["a"].X + n["a"].W/2); gap < 72-0.5 {
		t.Errorf("nodesep=1: gap %v", gap)
	}
	n = layoutOf(t, "digraph { ranksep=1; a -> b }")
	if gap := n["a"].Y - n["a"].H/2 - (n["b"].Y + n["b"].H/2); !approx(gap, 72) {
		t.Errorf("ranksep=1: gap %v", gap)
	}
	n = layoutOf(t, "digraph { a -> b -> c }")
	if !approx(n["a"].X, n["b"].X) || !approx(n["b"].X, n["c"].X) {
		t.Errorf("straight chain: %v %v %v", n["a"].X, n["b"].X, n["c"].X)
	}
	n = layoutOf(t, "digraph { a -> x; c -> y; b -> x; d -> y }")
	if !approx(n["x"].X, (n["a"].X+n["b"].X)/2) || !approx(n["y"].X, (n["c"].X+n["d"].X)/2) {
		t.Errorf("heads between their tails: x %v of %v %v, y %v of %v %v",
			n["x"].X, n["a"].X, n["b"].X, n["y"].X, n["c"].X, n["d"].X)
	}
	// Issue #46: with the ranks packed, c -> e is the edge whose ends are
	// in line, so the initial tree holds e under c, and the odd gap of 81
	// points between d and e leaves e the nearer to c.
	n = layoutOf(t, "digraph { node [shape=box, width=0.875]; a -> b; a -> c; c -> d; c -> e }")
	if !approx(n["c"].X-n["d"].X, 41) || !approx(n["e"].X-n["c"].X, 40) {
		t.Errorf("odd gap under c: d %v c %v e %v", n["d"].X, n["c"].X, n["e"].X)
	}
}

// The reference balances the two branches against the gap for the flat
// label before centering their common end when it has a neighbor on the left.
func TestFlatLabelPositioning(t *testing.T) {
	const flat = `b -> c [minlen=0, label="test"]`
	for _, branches := range []string{"a -> b; a -> c", "b -> a; c -> a"} {
		n := layoutOf(t, "digraph { a; "+flat+"; "+branches+" }")
		if !approx(n["a"].X-n["b"].X, 45) || !approx(n["c"].X-n["a"].X, 46) {
			t.Errorf("%s alone: b %g, a %g, c %g", branches, n["b"].X, n["a"].X, n["c"].X)
		}
		n = layoutOf(t, "digraph { l -> a [minlen=0]; "+flat+"; "+branches+" }")
		if !approx(n["a"].X-n["b"].X, 54) || !approx(n["c"].X-n["a"].X, 37) {
			t.Errorf("%s with left neighbor: b %g, a %g, c %g", branches, n["b"].X, n["a"].X, n["c"].X)
		}
	}

	// The two half-widths add up to 38.5 points. With a label the
	// reference takes 38 points for the nodes and 19 for either label.
	const nodes = `node [shape=rect, label=""]; a [width=0.555556]; b [width=0.513889]`
	for _, label := range []string{`"flat"`, `<<TABLE FIXEDSIZE="TRUE" WIDTH="19" HEIGHT="17"><TR><TD></TD></TR></TABLE>>`} {
		n := layoutOf(t, "digraph { "+nodes+"; a -> b [minlen=0, label="+label+"] }")
		if gap := n["b"].X - n["a"].X; !approx(gap, 75) {
			t.Errorf("label %s: centers %g points apart, want 75", label, gap)
		}
	}
}

// Every rank between the ends of a long edge holds one virtual node of it.
func TestVirtualNodes(t *testing.T) {
	ranks := []int{0, 1, 2, 3}
	g, chains := buildRanked(ranks, [][2]int{{0, 3}, {0, 1}, {3, 0}}, nil, nil)
	if len(chains[0]) != 4 || len(chains[1]) != 2 {
		t.Fatalf("chains %v", chains)
	}
	for i, v := range chains[0] {
		if g.nodes[v].rank != i {
			t.Errorf("node %d of the chain on rank %d", i, g.nodes[v].rank)
		}
		if i > 0 && i < 3 && g.nodes[v].real >= 0 {
			t.Errorf("inner node %d is not virtual", i)
		}
	}
	// A reversed edge between the same nodes shares the chain.
	if &chains[2][0] != &chains[0][0] || g.nodes[chains[0][1]].count != 2 {
		t.Errorf("parallel edges do not share their chain")
	}
}

func TestFunnel(t *testing.T) {
	src, dst := Point{0, 100}, Point{0, 0}
	tests := []struct {
		gates []gate
		want  []Point
	}{
		{[]gate{{60, -10, 10}, {40, -10, 10}}, []Point{src, dst}},
		{[]gate{{60, 10, 20}, {40, 10, 20}}, []Point{src, {10, 60}, {10, 40}, dst}},
		{[]gate{{60, -20, -10}, {40, -20, -10}}, []Point{src, {-10, 60}, {-10, 40}, dst}},
		{[]gate{{75, 10, 30}, {25, -30, -10}}, []Point{src, {10, 75}, {-10, 25}, dst}},
	}
	for _, tt := range tests {
		got := funnel(src, dst, tt.gates)
		if fmt.Sprint(got) != fmt.Sprint(tt.want) {
			t.Errorf("funnel(%v) = %v, want %v", tt.gates, got, tt.want)
		}
	}
}

func edgesOf(t *testing.T, src string) (*Result, []EdgeResult) {
	t.Helper()
	res, err := Layout(context.Background(), buildGraph(t, src))
	if err != nil {
		t.Fatal(err)
	}
	return res, res.Edges
}

func nodeNamed(res *Result, name string) *NodeResult {
	for i := range res.Nodes {
		if res.Nodes[i].Node.Name == name {
			return &res.Nodes[i]
		}
	}
	return nil
}

// sample returns points along a curve.
func sample(pts []Point) []Point {
	var out []Point
	for _, s := range segments(pts) {
		for k := 0; k <= 20; k++ {
			out = append(out, cubic(s, float64(k)/20))
		}
	}
	return out
}

// Two edges converge at c. The label of the left edge and the right
// edge turn at opposite sides of the same space. With a third edge
// through the rank, the straight edge on the right bounds the label.
func TestLabelBetweenConvergingEdges(t *testing.T) {
	const src = `digraph {
		node [shape=box, label="", width=1]
		a -> c [label=<<TABLE FIXEDSIZE="TRUE" WIDTH="%d" HEIGHT="14"><TR><TD></TD></TR></TABLE>>]
	`
	for _, tc := range []struct {
		width       int
		extra       string
		label, bend float64
	}{
		{54, "", 49, 76},
		{54, "x -> b", 38, 65},
		{54, "a -> d", 62, 0},
		{32, "", 41.2, 0},
	} {
		res, _ := edgesOf(t, fmt.Sprintf(src, tc.width)+tc.extra+"; b -> c }")
		a := nodeNamed(res, "a")
		left, right := edgeOf(t, res, "a", "c"), edgeOf(t, res, "b", "c")
		if dx := left.LabelPos.X - a.X; math.Abs(dx-tc.label) > 1 {
			t.Errorf("with %q: label %g points right of a, want %g", tc.extra, dx, tc.label)
		}
		if tc.bend == 0 {
			if len(right.Points) != 4 {
				t.Errorf("with %q: want a straight edge, got %v", tc.extra, right.Points)
			}
		} else if len(right.Points) != 7 || !approx(right.Points[3].X-a.X, tc.bend) {
			t.Errorf("with %q: want a bend %g points right of a, got %v", tc.extra, tc.bend, right.Points)
		}
	}
}

func TestRoutingScenarios(t *testing.T) {
	res, es := edgesOf(t, "digraph { a -> b -> c; a -> c }")
	b := nodeNamed(res, "b")
	for _, q := range sample(es[2].Points) {
		if insideShape(b, Point{q.X - b.X, q.Y - b.Y}) {
			t.Fatalf("edge a->c passes through b at %v", q)
		}
	}

	// The routes of x -> b and y -> p cross. The reference places the
	// label of x -> b beyond the right side of p, left of the center of y.
	res, es = edgesOf(t, `digraph {
		a -> b; c -> a;
		x -> p [minlen=2, label="I"]; x -> q [minlen=2, label="II"];
		x -> b [minlen=2, label="L"]; y -> p [minlen=2]; y -> b [minlen=2];
	}`)
	p, y := nodeNamed(res, "p"), nodeNamed(res, "y")
	if x := es[4].LabelPos.X; x <= p.X+p.W/2 || x >= y.X {
		t.Errorf("label on x -> b at %v, want between %v and %v", x, p.X+p.W/2, y.X)
	}

	_, es = edgesOf(t, "digraph { a -> b; a -> b }")
	if fmt.Sprint(es[0].Points) == fmt.Sprint(es[1].Points) {
		t.Error("two edges between the same nodes share one curve")
	}

	res, es = edgesOf(t, "digraph { a -> a }")
	a := nodeNamed(res, "a")
	start := es[0].Points[0]
	if d := (start.X-a.X)*(start.X-a.X)/(a.W*a.W/4) + (start.Y-a.Y)*(start.Y-a.Y)/(a.H*a.H/4); d < 0.95 || d > 1.05 {
		t.Errorf("loop does not start on the outline of a: %v", start)
	}
	if es[0].Head.Shape == "" || !(maxX(es[0].Points) > a.X+a.W/2) {
		t.Errorf("loop is not beside the node: %+v", es[0])
	}

	// Spec scenario "Flat edge over a node": the curve of a -> c goes over
	// b, and the drawing is 60 points high, within 2%, where its nodes are 36.
	res, es = edgesOf(t, "digraph { a -> c [minlen=0]; b -> c [minlen=0] }")
	b = nodeNamed(res, "b")
	over := false
	for _, q := range sample(es[0].Points) {
		if math.Abs(q.X-b.X) < b.W/2 && q.Y > b.Y+b.H/2 {
			over = true
		}
	}
	if !over || math.Abs(res.Height-60) > 1.2 || b.H != 36 {
		t.Errorf("flat edge over a node: over b %v, drawing %g points high, nodes %g", over, res.Height, b.H)
	}

	// Spec scenario "Label clear of an edge routed before": the label of
	// x -> l lies 28 points right of l, within 2 points.
	res, es = edgesOf(t, `digraph { l -> m; x -> r; x -> l [label="LLLLLL"] }`)
	l := nodeNamed(res, "l")
	for _, e := range es {
		if d := e.LabelPos.X - l.X; e.Edge.Head.Name == "l" && math.Abs(d-28) > 2 {
			t.Errorf("label clear of an edge routed before: %g points right of l", d)
		}
	}

	_, es = edgesOf(t, "digraph { splines=polyline; a -> b -> c; a -> c }")
	for _, e := range es {
		for _, s := range segments(e.Points) {
			if c1, c2 := cross(s[0], s[3], s[1]), cross(s[0], s[3], s[2]); c1*c1 > 1e-6 || c2*c2 > 1e-6 {
				t.Errorf("polyline edge %s->%s has a curved segment %v", e.Edge.Tail.Name, e.Edge.Head.Name, s)
			}
		}
	}
}

func checkCubic(t *testing.T, got []Point, want [4]Point) {
	t.Helper()
	if !slices.EqualFunc(got, want[:], func(p, q Point) bool {
		return approx(p.X, q.X) && approx(p.Y, q.Y)
	}) {
		t.Errorf("curve %v, want %v", got, want)
	}
}

func TestNodeClipping(t *testing.T) {
	for _, tt := range []struct {
		attrs string
		y     [4]float64
	}{
		{"", [4]float64{71.697, 60.846, 46.917, 36.104}},
		{"node [shape=box]", [4]float64{71.697, 60.846, 46.917, 36.104}},
		{"splines=polyline", [4]float64{71.697, 60.846, 46.917, 36.104}},
		{"ranksep=0.75", [4]float64{89.614, 74.186, 51.767, 36.35}},
		{"ranksep=1", [4]float64{107.97, 88.306, 56.135, 36.341}},
		{"node [penwidth=5]", [4]float64{69.501, 59.792, 48.089, 38.394}},
	} {
		t.Run(tt.attrs, func(t *testing.T) {
			_, es := edgesOf(t, "digraph { "+tt.attrs+" a -> b [arrowhead=none] }")
			checkCubic(t, es[0].Points, [4]Point{{27, tt.y[0]}, {27, tt.y[1]}, {27, tt.y[2]}, {27, tt.y[3]}})
		})
	}
	_, es := edgesOf(t, "digraph { a -> b [minlen=0, dir=none] }")
	checkCubic(t, es[0].Points, [4]Point{{54.281, 18}, {60.104, 18}, {65.927, 18}, {71.75, 18}})
	_, es = edgesOf(t, "digraph { rankdir=LR; a -> b [minlen=0, dir=none] }")
	checkCubic(t, es[0].Points, [4]Point{{27, 53.51}, {27, 47.72}, {27, 41.93}, {27, 36.141}})
	_, es = edgesOf(t, "digraph { a -> b; b -> a }")
	checkCubic(t, es[1].Points, [4]Point{{32.862, 35.789}, {33.663, 43.248}, {33.922, 52.237}, {33.639, 60.686}})
	_, es = edgesOf(t, "digraph { a [shape=plaintext, penwidth=5]; a -> b [dir=none] }")
	checkCubic(t, es[0].Points, [4]Point{{27, 72.055}, {27, 61.211}, {27, 47.183}, {27, 36.275}})
}

func TestNoteFolderComponentClipping(t *testing.T) {
	const fan = `digraph { rankdir=BT; a [shape=%s label=A]; a -> {b c d e} [arrowhead=none] }`
	for _, tc := range []struct {
		src    string
		starts []Point // last two edges, in inches from plain output
	}{
		{fan, []Point{{1.9986, 0.50421}, {2.2496, 0.50671}}},
		{strings.Replace(fan, "label=A", "label=A penwidth=6", 1), []Point{{2.0169, 0.53989}, {2.2889, 0.53213}}},
		{`digraph { rankdir=RL; nodesep=0.625; a [shape=%s label=A]; a -> {b c} [arrowhead=none] }`, []Point{{1.2444, 0.97641}, {1.2444, 0.63887}}},
		{`digraph { {b c d e} -> a; a [shape=%s label=A] }`, nil},
	} {
		_, box := edgesOf(t, fmt.Sprintf(tc.src, "box"))
		for _, shape := range []string{"note", "folder", "component"} {
			src := fmt.Sprintf(tc.src, shape)
			_, edges := edgesOf(t, src)
			for i, e := range edges {
				if !slices.Equal(e.Points, box[i].Points) || e.HeadEnd != box[i].HeadEnd || e.Head.Tip != box[i].Head.Tip {
					t.Errorf("%s: edge %d differs from box", src, i)
				}
			}
			for i, want := range tc.starts {
				got := edges[len(edges)-len(tc.starts)+i].Points[0]
				if !approx(got.X, want.X*72) || !approx(got.Y, want.Y*72) {
					t.Errorf("%s: start %v, want %v inches", src, got, want)
				}
			}
		}
	}
}

func TestDoubleCircleClipping(t *testing.T) {
	for _, tc := range []struct {
		dir, pen   string
		start, end float64
	}{
		{"LR", "1", 0.61547, 1.1071},
		{"LR", "6", 0.65037, 1.0701},
		{"RL", "1", 1.1068, 0.61511},
	} {
		res, edges := edgesOf(t, `digraph { rankdir=`+tc.dir+`; node [shape=doublecircle label="" penwidth=`+tc.pen+`]; a -> b [arrowhead=none] }`)
		points := edges[0].Points
		if res.Width != 124 || res.Height != 44 || !approx(points[0].X, tc.start*72) || !approx(points[len(points)-1].X, tc.end*72) {
			t.Errorf("%s penwidth=%s: bounds %g by %g, edge %v", tc.dir, tc.pen, res.Width, res.Height, points)
		}
	}
	_, edges := edgesOf(t, `digraph { rankdir=LR; node [shape=doublecircle label=""]; a -> b }`)
	// DOT reports the attachment, SVG the tip before the stroke.
	if e := edges[0]; dist(e.HeadEnd, Point{79.712, 22}) > 0.01 || dist(e.Head.Tip, Point{78.2, 22}) > 0.01 {
		t.Errorf("attachment %v, arrow tip %v", e.HeadEnd, e.Head.Tip)
	}

	// An axial edge alone cannot distinguish the outer circle from its box.
	const fan = `digraph { a [shape=doublecircle label="" %s]; a -> {b c d} [arrowhead=none] }`
	_, normal := edgesOf(t, fmt.Sprintf(fan, ""))
	_, bold := edgesOf(t, fmt.Sprintf(fan, "style=bold"))
	_, wide := edgesOf(t, fmt.Sprintf(fan, "penwidth=6"))
	for i, e := range normal {
		if !slices.Equal(e.Points, bold[i].Points) {
			t.Errorf("bold moved edge %d", i)
		}
	}
	if p := normal[0].Points[0]; !approx(p.X, 1.1678*72) || !approx(p.Y, 1.0787*72) {
		t.Errorf("diagonal start %v", p)
	}
	if p := wide[0].Points[0]; !approx(p.X, 1.1431*72) || !approx(p.Y, 1.0533*72) {
		t.Errorf("wide diagonal start %v", p)
	}
}

func TestBorderlessClipping(t *testing.T) {
	for _, shape := range []string{"plain", "none", "plaintext"} {
		want := 0.74899 * 72
		if shape == "plain" {
			want = 0.13874 * 72
		}
		for _, style := range []string{"penwidth=1", "penwidth=6", "penwidth=6 style=filled"} {
			_, edges := edgesOf(t, `digraph {rankdir=LR; a [label="A" shape=`+shape+" "+style+`]; a -> b [arrowhead=none]}`)
			if x := edges[0].Points[0].X; !approx(x, want) {
				t.Errorf("%s %s: edge starts at x=%g, want %g", shape, style, x, want)
			}
		}
	}
	const fan = `digraph { a [shape=none label="A" style="filled"]; a -> {b c d} [arrowhead=none] }`
	_, square := edgesOf(t, fan)
	_, rounded := edgesOf(t, strings.Replace(fan, "filled", "rounded,filled", 1))
	for i, e := range square {
		if !slices.Equal(e.Points, rounded[i].Points) {
			t.Errorf("rounding the fill moved edge %d from %v to %v", i, e.Points, rounded[i].Points)
		}
	}
}

func TestEmptyPlainNodeEdges(t *testing.T) {
	for _, edge := range []string{"a -> b", "b -> a", "a -> a"} {
		_, edges := edgesOf(t, `digraph { a [shape=plain label=""]; `+edge+` }`)
		if len(edges) != 1 || len(edges[0].Points) == 0 {
			t.Fatalf("%s: missing edge geometry", edge)
		}
		for _, p := range edges[0].Points {
			if math.IsInf(p.X, 0) || math.IsInf(p.Y, 0) || math.IsNaN(p.X) || math.IsNaN(p.Y) {
				t.Errorf("%s: nonfinite point %v", edge, p)
			}
		}
	}
}

func TestSmallPointClipping(t *testing.T) {
	const point = `a [shape=point, width=.01, label=""]; `
	_, es := edgesOf(t, "digraph { "+point+"a -> b [dir=none] }")
	checkCubic(t, es[0].Points, [4]Point{{27, 71.848}, {27, 69.966}, {27, 50.989}, {27, 36.308}})
	_, es = edgesOf(t, "digraph { "+point+"{rank=same; a; c} a -> b [dir=none] }")
	checkCubic(t, es[0].Points, [4]Point{{27, 88.949}, {27, 87.525}, {27, 56.438}, {27, 36.191}})
}

func TestLongEdgeWithAlignedVirtualNodes(t *testing.T) {
	res, _ := edgesOf(t, `digraph { a -> b [arrowhead=none]; a -> c -> d -> e -> f -> b }`)
	pts := edgeOf(t, res, "a", "b").Points
	if len(pts) != 10 {
		t.Fatalf("edge a -> b has %d points, want three cubics", len(pts))
	}
	for _, q := range pts[2:8] {
		if q.X != pts[3].X {
			t.Fatalf("expected a vertical middle segment and vertical end tangents, got %v", pts)
		}
	}
	if !approx(pts[3].Y, nodeNamed(res, "d").Y+1) || !approx(pts[6].Y, nodeNamed(res, "e").Y-1) {
		t.Errorf("vertical segment from %v to %v, want it to span d and e", pts[3], pts[6])
	}
}

func TestEdgeLabelWithoutIntermediateRank(t *testing.T) {
	res := layoutResolved(t, `digraph {
		ranksep=1.5; edge [arrowhead=none];
		a -> b [minlen=0, label="left"]; a -> c [label="other"];
		c -> d [headlabel="x"]; b -> d;
	}`)
	// b lies on the rank that holds the label of a -> c. The reference
	// places a 26 points right of b and the label of a -> b near (31,306).
	dx := nodeNamed(res, "a").X - nodeNamed(res, "b").X
	p := edgeOf(t, res, "a", "b").LabelPos
	if math.Abs(dx-26) > 1.1 || math.Abs(p.X-30.66) > 1 || math.Abs(p.Y-306.37) > 1 {
		t.Errorf("horizontal distance a-b = %g, label at %v", dx, p)
	}
}

// A return edge can clear the outside of the ranks in two cubics. In the
// fork and join, the left edge of a previously routed label is its curve.
func TestReturnEdgeOutsideRanks(t *testing.T) {
	for _, tc := range []struct {
		name, dot string
		edge      int
		bend      Point
		width     float64
	}{
		{"right", `digraph { a -> b -> c; c -> a; a -> d [label="x"] }`, 2, Point{135, 73}, 138.47},
		{"left", `digraph {
			c; f; j; r; a; b; d
			r -> f; f -> a; f -> b; a -> j; b -> j; j -> c
			c -> d [label="yes"]; c -> a [label="retry"]
		}`, 5, Point{6.74, 73}, 213.74},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, es := edgesOf(t, tc.dot)
			pts := es[tc.edge].Points
			if len(pts) != 7 {
				t.Fatalf("return edge has %d control points, want 7", len(pts))
			}
			if dist(pts[3], tc.bend) > 1 || math.Abs(res.Width-tc.width) > 1 {
				t.Errorf("bend %v, width %.2f; want %v and %.2f within one point", pts[3], res.Width, tc.bend, tc.width)
			}
		})
	}
}

func maxX(pts []Point) float64 {
	m := pts[0].X
	for _, p := range pts {
		m = max(m, p.X)
	}
	return m
}

func TestArrowScenarios(t *testing.T) {
	res, es := edgesOf(t, "digraph { a -> b [dir=back] }")
	if es[0].Head.Shape != "" || es[0].Tail.Shape != "normal" {
		t.Fatalf("dir=back: head %q, tail %q", es[0].Head.Shape, es[0].Tail.Shape)
	}
	a := nodeNamed(res, "a")
	if es[0].Tail.Tip.Y < a.Y-a.H/2-3 {
		t.Errorf("tail arrow does not point at a: tip %v", es[0].Tail.Tip)
	}
	_, es = edgesOf(t, "digraph { a -> b [arrowhead=empty]; c -> d [arrowhead=none]; e -> f [arrowsize=2] }")
	if es[0].Head.Shape != "empty" || es[1].Head.Shape != "" {
		t.Errorf("arrowheads %q %q", es[0].Head.Shape, es[1].Head.Shape)
	}
	if l := dist(es[2].Head.Base, es[2].Head.Tip); !approx(l, 2*arrowLength) {
		t.Errorf("arrowsize=2: length %v", l)
	}
}

func TestArrowClipping(t *testing.T) {
	for _, tt := range []struct {
		attrs          string
		end, base, tip float64
	}{
		{"arrowhead=normal", 47.536, 47.62, 37.62},
		{"arrowhead=empty", 47.536, 47.62, 37.62},
		{"style=bold", 47.536, 49.13, 39.13},
		{"penwidth=3", 50.41, 50.64, 40.64},
		{"penwidth=5", 52.146, 52.34, 42.34},
		{"arrowsize=2", 57.364, 57.62, 37.62},
		{"arrowsize=0, penwidth=2", 36.104, 36.104, 36.104},
	} {
		res := layoutResolved(t, "digraph { a -> b ["+tt.attrs+"] }")
		e := res.Edges[0]
		p := ArrowPolygon(e.Head)
		if !approx(e.Points[len(e.Points)-1].Y, tt.end) || !approx(p[0].Y, tt.base) || !approx(p[1].Y, tt.tip) {
			t.Errorf("%s: curve %v, polygon %v", tt.attrs, e.Points, p)
		}
	}

	_, es := edgesOf(t, "digraph { a -> b [dir=both] }")
	checkCubic(t, es[0].Points, [4]Point{{27, 60.24}, {27, 56.012}, {27, 51.659}, {27, 47.438}})
	_, es = edgesOf(t, "digraph { rankdir=RL; a -> b [dir=both] }")
	checkCubic(t, es[0].Points, [4]Point{{78.179, 18}, {74.045, 18}, {69.837, 18}, {65.705, 18}})
	_, es = edgesOf(t, "digraph { a -> b [dir=both]; b -> a [dir=both] }")
	checkCubic(t, es[1].Points, [4]Point{{33.631, 47.074}, {33.787, 51.557}, {33.79, 56.198}, {33.639, 60.686}})
	_, es = edgesOf(t, "digraph { a -> b [dir=both, arrowsize=4] }")
	checkCubic(t, es[0].Points, [4]Point{{27, 36.358}, {27, 36.316}, {27, 36.274}, {27, 36.231}})
	if !approx(es[0].Tail.Tip.Y, 70.18) || !approx(es[0].Head.Tip.Y, 37.62) {
		t.Errorf("oversized arrows: %v, %v", es[0].Tail, es[0].Head)
	}
}

func TestDocumentationStylesClipping(t *testing.T) {
	src, err := os.ReadFile("../../testdata/conformance/cases/output-formats/documentation-styles.gv")
	if err != nil {
		t.Fatal(err)
	}
	res, es := edgesOf(t, string(src))
	if !approx(res.Width, 97.967) || !approx(res.Height, 219.4) {
		t.Errorf("drawing size %g by %g", res.Width, res.Height)
	}
	checkCubic(t, es[0].Points, [4]Point{{48.984, 183.1}, {48.984, 175.81}, {48.984, 167.13}, {48.984, 158.94}})
	checkCubic(t, es[1].Points, [4]Point{{48.984, 111.1}, {48.984, 104.03}, {48.984, 95.45}, {48.984, 86.714}})
}

func TestInvisibleEdgeAndGraphLabel(t *testing.T) {
	res, es := edgesOf(t, "digraph { a -> b [style=invis] }")
	if !es[0].Invisible || !(nodeNamed(res, "a").Y > nodeNamed(res, "b").Y) {
		t.Errorf("invisible edge: %+v", es[0])
	}
	res, _ = edgesOf(t, `digraph { label="Title"; a }`)
	a := nodeNamed(res, "a")
	if len(res.Label.Lines) != 1 || !(res.LabelPos.Y < a.Y-a.H/2) || !approx(res.LabelPos.X, res.Width/2) {
		t.Errorf("graph label at %v, node a at %v,%v", res.LabelPos, a.X, a.Y)
	}
}

func TestNodeSizeScenarios(t *testing.T) {
	n := layoutOf(t, `digraph { a [label="a fairly long label"]; b [shape=rect, label="", width=2, height=1]; c [shape=point, label="x"]; d [shape=circle] }`)
	if !(n["a"].W > 54) || n["a"].Label.Width+labelMarginX > n["a"].W {
		t.Errorf("wide label: node %v wide for a label %v wide", n["a"].W, n["a"].Label.Width)
	}
	if !approx(n["b"].W, 144) || !approx(n["b"].H, 72) {
		t.Errorf("rect 2x1: %v x %v", n["b"].W, n["b"].H)
	}
	if n["c"].Shape != "point" || len(n["c"].Label.Lines) != 0 {
		t.Errorf("point: %+v", n["c"])
	}
	if !approx(n["d"].W, n["d"].H) {
		t.Errorf("circle: %v x %v", n["d"].W, n["d"].H)
	}
}

func TestNoteFolderComponentSizes(t *testing.T) {
	const table = `<<TABLE BORDER="0" CELLBORDER="0" CELLSPACING="0" CELLPADDING="0"><TR><TD FIXEDSIZE="TRUE" WIDTH="72" HEIGHT="30"></TD></TR></TABLE>>`
	for _, tc := range []struct {
		attrs string
		w, h  float64
	}{
		{`label=A`, 54, 36},
		{`label="" width=0 height=0`, 0.72, 1.44},
		{`label="wide label" width=0 height=0`, 1.0267 * 72, 24.8},
		{`label="" width=1 height=0.25`, 72, 18},
		{"label=" + table, 88, 38},
	} {
		nodes := layoutOf(t, "digraph { node ["+tc.attrs+"]; a [shape=note]; b [shape=folder]; c [shape=component]; d [shape=box] }")
		box := nodes["d"]
		for _, name := range []string{"a", "b", "c"} {
			n := nodes[name]
			if n.W != box.W || n.H != box.H || !approx(n.W, tc.w) || !approx(n.H, tc.h) {
				t.Errorf("%s %s: %g by %g, want %g by %g", n.Shape, tc.attrs, n.W, n.H, tc.w, tc.h)
			}
		}
	}
	for _, dir := range []string{"TB", "BT", "LR", "RL"} {
		res := layoutResolved(t, "digraph { rankdir="+dir+"; node [label=A style=rounded]; a [shape=note]; b [shape=folder]; c [shape=component]; a -> b -> c }")
		w, h := 54., 180.
		if dir == "LR" || dir == "RL" {
			w, h = 234, 36
		}
		if res.Width != w || res.Height != h {
			t.Errorf("%s bounds %g by %g, want %g by %g", dir, res.Width, res.Height, w, h)
		}
		for _, n := range res.Nodes {
			if n.W != 54 || n.H != 36 || n.Rounded {
				t.Errorf("%s %s: %g by %g, rounded %t", dir, n.Shape, n.W, n.H, n.Rounded)
			}
		}
	}
}

func TestNoteFolderComponentOutlines(t *testing.T) {
	for _, tc := range []struct {
		w, h, fold, tab, base float64
	}{
		{54, 36, 6, 4, 27},
		{144, 72, 6, 4, 27},
		{18, 72, 3, 2, 13.5},
		{72, 18, 3, 2, 13.5},
		{36, 9, 1.5, 1, 6.75},
		{7.2, 7.2, 1.2, 0.8, 5.4},
	} {
		w, h, f, d := tc.w, tc.h, tc.fold, tc.tab
		// Reference coordinates start at the lower left of the box.
		check := func(shape string, got, want []Point) {
			t.Helper()
			if len(got) != len(want) {
				t.Fatalf("%s: %d points, want %d", shape, len(got), len(want))
			}
			for i, p := range got {
				if q := add(p, Point{w / 2, h / 2}); dist(q, want[i]) > 1e-9 {
					t.Errorf("%s %g by %g point %d: %v, want %v", shape, w, h, i, q, want[i])
				}
			}
		}
		check("note", PolygonVertices("note", w, h), []Point{{w - f, h}, {0, h}, {0, 0}, {w, 0}, {w, h - f}})
		note := PolygonLines("note", w, h)
		check("note", note[0], []Point{{w - f, h}, {w - f, h - f}})
		check("note", note[1], []Point{{w, h - f}, {w - f, h - f}})
		check("folder", PolygonVertices("folder", w, h), []Point{
			{w, h}, {w - f/2, h + d}, {w - tc.base + f/2, h + d}, {w - tc.base, h}, {0, h}, {0, 0}, {w, 0},
		})
		check("component", PolygonVertices("component", w, h), []Point{
			{w, h}, {0, h}, {0, h - d}, {-d, h - d}, {-d, h - 2*d}, {0, h - 2*d},
			{0, 2 * d}, {-d, 2 * d}, {-d, d}, {0, d}, {0, 0}, {w, 0},
		})
		tabs := PolygonLines("component", w, h)
		check("component", tabs[0], []Point{{0, h - d}, {d, h - d}, {d, h - 2*d}, {0, h - 2*d}})
		check("component", tabs[1], []Point{{0, 2 * d}, {d, 2 * d}, {d, d}, {0, d}})
	}
}

func TestDoubleCircleSizes(t *testing.T) {
	const table = `<<TABLE BORDER="0" CELLBORDER="0" CELLSPACING="0" CELLPADDING="0"><TR><TD FIXEDSIZE="TRUE" WIDTH="48" HEIGHT="12"></TD></TR></TABLE>>`
	for _, tc := range []struct {
		attrs    string
		diameter float64 // outer diameter in inches from plain output
	}{
		{`label=""`, 0.61111},
		{`label="" width=1`, 1.1111},
		{`label="" height=0.25`, 0.36111},
		{`label="" width=0 height=0`, 0.13111},
		{`label=A`, 0.6114},
		{`label=A width=1 height=0.75`, 1.1111},
		{`label="wide label"`, 1.5275},
		{`label="A\nB"`, 0.92821},
		{"label=" + table, 1.1802},
	} {
		nodes := layoutOf(t, "digraph { node ["+tc.attrs+"]; a [shape=doublecircle]; b [shape=circle] }")
		a, b := nodes["a"], nodes["b"]
		if !approx(a.W, tc.diameter*72) || a.W != a.H || a.W != b.W+8 || a.H != b.H+8 {
			t.Errorf("%s: doublecircle %g by %g, circle %g by %g", tc.attrs, a.W, a.H, b.W, b.H)
		}
	}
	res := layoutResolved(t, `digraph { a [shape=circle label=A]; b [shape=doublecircle label=A style=filled color=red fillcolor=yellow]; a -> b }`)
	if !approx(res.Width, 0.6114*72) || !approx(res.Height, 1.6117*72) {
		t.Errorf("mixed graph bounds %g by %g", res.Width, res.Height)
	}
}

func TestBorderlessNodeSizes(t *testing.T) {
	for _, tc := range []struct {
		attrs                  string
		w, h, paddedW, paddedH float64
	}{
		{`label="A"`, 10.11, 16.8, 54, 36},
		{`label="A" width=2 height=1`, 10.11, 16.8, 144, 72},
		{`label="A" width=0 height=0`, 10.11, 16.8, 26.11, 24.8},
		{`label="A\nB"`, 10.11, 33.6, 54, 41.6},
		{`label=""`, 0, 0, 54, 36},
	} {
		nodes := layoutOf(t, "digraph { node ["+tc.attrs+"]; a [shape=plain]; b [shape=none]; c [shape=plaintext] }")
		for _, name := range []string{"a", "b", "c"} {
			w, h := tc.paddedW, tc.paddedH
			if name == "a" {
				w, h = tc.w, tc.h
			}
			n := nodes[name]
			if !approx(n.W, w) || !approx(n.H, h) {
				t.Errorf("%s %s: %g by %g, want %g by %g", n.Shape, tc.attrs, n.W, n.H, w, h)
			}
		}
	}
	res := layoutResolved(t, `digraph { a [shape=plain label=""] }`)
	if len(res.Nodes) != 1 || res.Width != 0 || res.Height != 0 || res.Nodes[0].X != 0 || res.Nodes[0].Y != 0 {
		t.Errorf("empty plain node: %g by %g, nodes %+v", res.Width, res.Height, res.Nodes)
	}
}

func TestOutlines(t *testing.T) {
	for _, tt := range []struct {
		shape string
		in    []Point
		out   []Point
	}{
		{"ellipse", []Point{{26, 0}, {0, 17}}, []Point{{27.5, 0}, {20, 14}}},
		{"rect", []Point{{26, 17}}, []Point{{28, 0}, {0, 19}}},
		{"diamond", []Point{{13, 8}}, []Point{{14, 10}}},
		{"hexagon", []Point{{26, 0}, {13, 17}}, []Point{{25, 15}}},
		{"octagon", []Point{{26, 7}, {11, 17}}, []Point{{26, 15}}},
	} {
		n := &NodeResult{Shape: tt.shape, W: 54, H: 36}
		for _, p := range tt.in {
			if !insideShape(n, p) {
				t.Errorf("%s: %v should be inside", tt.shape, p)
			}
		}
		for _, p := range tt.out {
			if insideShape(n, p) {
				t.Errorf("%s: %v should be outside", tt.shape, p)
			}
		}
	}
}

func TestRoundedShapes(t *testing.T) {
	n := layoutOf(t, `digraph { a [shape=rect, style=rounded, label="", width=1, height=0.5]; b [shape=diamond, style=rounded, label="", width=1, height=0.5] }`)
	a := n["a"]
	if !a.Rounded || !approx(a.W, 72) || !approx(a.H, 36) || !approx(CornerRadius(a.W, a.H), 12) {
		t.Errorf("rounded rect: %+v", a)
	}
	if b := n["b"]; !b.Rounded || b.W != 72 || b.H != 36 {
		t.Errorf("rounded diamond: %+v", b)
	}
	// Inside the bounding box but outside the rounded corner.
	if insideShape(&a, Point{35.5, 17.5}) || !insideShape(&a, Point{35.5, 0}) {
		t.Error("corner of the rounded rectangle")
	}
	if got := CornerRadius(14.4, 36); !approx(got, 4.8) {
		t.Errorf("radius of a 14.4 x 36 rectangle: %v", got)
	}
}

func TestDrawingStyles(t *testing.T) {
	res := layoutResolved(t, `digraph {
		graph [style="filled,dotted", color=blue, penwidth=3]
		node [style="filled,dashed,bold", penwidth=1]
		subgraph cluster_x { a; b [style=bold, penwidth=0]; c [style="filled,striped"] }
		a -> b [style="dashed,solid,bold", penwidth=0.5]
	}`)
	cl := clusterOf(t, res, "cluster_x")
	if !cl.Filled || cl.Fill() != "blue" || cl.PenWidth != 3 || !slices.Equal(cl.LineStyles, []string{"dotted"}) {
		t.Errorf("inherited cluster style %+v", cl.DrawingStyle)
	}
	nodes := nodesOf(res)
	if n := nodes["a"]; !n.Filled || n.PenWidth != 1 || !slices.Equal(n.LineStyles, []string{"dashed"}) {
		t.Errorf("inherited node style %+v", n.DrawingStyle)
	}
	if n := nodes["b"]; n.Filled || n.PenWidth != 0 || len(n.LineStyles) != 0 {
		t.Errorf("local node style %+v", n.DrawingStyle)
	}
	if n := nodes["c"]; n.Filled || n.Style != "solid" {
		t.Errorf("unsupported list %+v", n.DrawingStyle)
	}
	if e := res.Edges[0]; e.PenWidth != 0.5 || !slices.Equal(e.LineStyles, []string{"dashed", "solid"}) {
		t.Errorf("edge style %+v", e.DrawingStyle)
	}
}

func TestInvisibleGeometry(t *testing.T) {
	draw := func(style string) *Result {
		return layoutResolved(t, `digraph { subgraph cluster_x {
			label="a wide cluster label"; style=`+style+`; b [style=`+style+`, label="endpoint"]; a -> b
		} }`)
	}
	visible, hidden := draw("solid"), draw("invis")
	c, h := visible.Clusters[0], hidden.Clusters[0]
	if !h.Invisible || c.X0 != h.X0 || c.X1 != h.X1 || c.Y0 != h.Y0 || c.Y1 != h.Y1 || c.LabelPos != h.LabelPos {
		t.Error("invisible cluster lost its bounds or label position")
	}
	if !nodesOf(hidden)["b"].Invisible || nodesOf(hidden)["a"].Invisible || signature(visible) != signature(hidden) {
		t.Error("unexpected node visibility or positions")
	}
	if hidden.Edges[0].Invisible || !slices.Equal(visible.Edges[0].Points, hidden.Edges[0].Points) {
		t.Error("edge to invisible node changed")
	}
}

func TestStrokeGeometry(t *testing.T) {
	base := layoutResolved(t, "digraph { a -> b }")
	wide := layoutResolved(t, "digraph { node [penwidth=5]; a -> b }")
	for i, n := range base.Nodes {
		w := wide.Nodes[i]
		if w.X != n.X || w.Y != n.Y || w.W != n.W || w.H != n.H {
			t.Errorf("penwidth moved or resized %s", n.Node.Name)
		}
	}
	e, w := base.Edges[0], wide.Edges[0]
	for _, delta := range []float64{e.Points[0].Y - w.Points[0].Y, w.Head.Tip.Y - e.Head.Tip.Y} {
		if math.Abs(delta-2) > 0.5 {
			t.Errorf("five-point node pen moved endpoint %g, want about 2", delta)
		}
	}
	bold := layoutResolved(t, "digraph { node [style=bold]; a -> b [style=bold] }").Edges[0]
	explicit := layoutResolved(t, "digraph { a -> b [penwidth=2] }").Edges[0]
	if !slices.Equal(e.Points, bold.Points) || explicit.Points[len(explicit.Points)-1].Y <= bold.Points[len(bold.Points)-1].Y {
		t.Error("only an explicit penwidth should shorten the curve")
	}
	want := ArrowPolygon(explicit.Head)
	for i, p := range ArrowPolygon(bold.Head) {
		if !approx(p.X, want[i].X) || !approx(p.Y, want[i].Y) {
			t.Errorf("bold arrow point %v, want %v", p, want[i])
		}
	}
}

func TestRankDirectionScenarios(t *testing.T) {
	for _, tc := range []struct {
		dir                string
		source, sink, a, b Point
	}{
		{"TB", Point{63, 162}, Point{63, 18}, Point{27, 90}, Point{99, 90}},
		{"BT", Point{63, 18}, Point{63, 162}, Point{27, 90}, Point{99, 90}},
		{"LR", Point{27, 45}, Point{207, 45}, Point{117, 72}, Point{117, 18}},
		{"RL", Point{207, 45}, Point{27, 45}, Point{117, 72}, Point{117, 18}},
	} {
		t.Run(tc.dir, func(t *testing.T) {
			draw := func(body string) *Result {
				return layoutResolved(t, "digraph { rankdir="+tc.dir+"; "+body+" }")
			}
			fork := draw("{rank=source; s} {rank=sink; t} s -> a; s -> b; a -> t; b -> t")
			nodes := nodesOf(fork)
			for name, want := range map[string]Point{"s": tc.source, "t": tc.sink, "a": tc.a, "b": tc.b} {
				n := nodes[name]
				if !approx(n.X, want.X) || !approx(n.Y, want.Y) {
					t.Errorf("%s at %g,%g, want %v", name, n.X, n.Y, want)
				}
			}

			res := draw(`a -> b [dir=both, arrowtail=empty, label="ab"]`)
			e := res.Edges[0]
			flow := normalize(sub(tc.sink, tc.source))
			if e.Tail.Shape != "empty" || e.Head.Shape != "normal" ||
				dist(normalize(sub(e.Head.Tip, e.Head.Base)), flow) > 0.01 ||
				dist(normalize(sub(e.Tail.Base, e.Tail.Tip)), flow) > 0.01 ||
				len(e.Points) == 0 || dist(e.Points[0], e.Tail.Base) > 0.5 || dist(e.Points[len(e.Points)-1], e.Head.Base) > 0.5 {
				t.Errorf("arrowheads %v %v, curve %v", e.Tail, e.Head, e.Points)
			}

			flat := draw("{rank=same; a; b; c} a -> b; b -> c; a -> c")
			b := nodesOf(flat)["b"]
			m := edgeOf(t, flat, "a", "c").middle
			if flow.Y != 0 && (b.Y-m.Y)*flow.Y < b.H/2 || flow.X != 0 && (b.X-m.X)*flow.X < b.W/2 {
				t.Errorf("flat edge at %v should clear node b at %g,%g", m, b.X, b.Y)
			}
			if m.X < 0 || m.Y < 0 || m.X > flat.Width || m.Y > flat.Height {
				t.Errorf("flat edge at %v outside %g x %g", m, flat.Width, flat.Height)
			}
		})
	}
}
