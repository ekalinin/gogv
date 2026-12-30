// SPDX-License-Identifier: MIT
// Provenance: observed dot 16.1.0

package layout

import (
	"context"
	"testing"
)

// twoPorts is the table of the "Node in line with a port" scenario: cells l
// and r side by side; stacked has cells t and b one above the other.
const (
	twoPorts = `<<TABLE BORDER="0" CELLBORDER="0" CELLSPACING="0" CELLPADDING="0"><TR><TD FIXEDSIZE="TRUE" WIDTH="40" HEIGHT="20" PORT="l"></TD><TD FIXEDSIZE="TRUE" WIDTH="60" HEIGHT="30" PORT="r"></TD></TR></TABLE>>`
	stacked  = `<<TABLE BORDER="0" CELLBORDER="0" CELLSPACING="0" CELLPADDING="0"><TR><TD FIXEDSIZE="TRUE" WIDTH="40" HEIGHT="20" PORT="t"></TD></TR><TR><TD FIXEDSIZE="TRUE" WIDTH="40" HEIGHT="30" PORT="b"></TD></TR></TABLE>>`
)

func TestEdgePortOffsets(t *testing.T) {
	for _, tt := range []struct {
		name string
		src  string
		want []portEnd
	}{
		{"TB", `digraph { a [shape=plaintext, label=` + twoPorts + `]; a:r -> b; a:l -> c; a:x -> d; a:n -> e; a:r -> a }`, []portEnd{
			{off: Point{20, 0}, half: Point{30, 15}, set: true, left: true},
			{off: Point{-30, 0}, half: Point{20, 15}, set: true, right: true},
			{}, {}, {},
		}},
		{"LR", `digraph { rankdir=LR; a [shape=plaintext, label=` + stacked + `]; a:t -> b; a:b -> c }`, []portEnd{
			{off: Point{15, 0}, half: Point{10, 20}, set: true, left: true},
			{off: Point{-10, 0}, half: Point{15, 20}, set: true, right: true},
		}},
		{"BT", `digraph { rankdir=BT; a [shape=plaintext, label=` + stacked + `]; a:t -> b; a:b -> c }`, []portEnd{
			{off: Point{0, -15}, half: Point{20, 10}, set: true, above: true},
			{off: Point{0, 10}, half: Point{20, 15}, set: true, below: true},
		}},
		{"RL", `digraph { rankdir=RL; a [shape=plaintext, label=` + twoPorts + `]; a:l -> b; a:r -> c }`, []portEnd{
			{off: Point{0, -30}, half: Point{15, 20}, set: true, above: true},
			{off: Point{0, 20}, half: Point{15, 30}, set: true, below: true},
		}},
	} {
		g := buildGraph(t, tt.src)
		res, err := Layout(context.Background(), g)
		if err != nil {
			t.Fatal(err)
		}
		index := map[string]int{}
		for i, n := range g.Nodes() {
			index[n.Name] = i
		}
		var ends [][2]int
		for _, e := range g.Edges() {
			ends = append(ends, [2]int{index[e.Tail.Name], index[e.Head.Name]})
		}
		ports := edgePorts(g, res.Nodes, ends, readParams(g).rankDir)
		for i, want := range tt.want {
			if got := ports[i][0]; got != want {
				t.Errorf("%s: tail port of edge %d: %+v, want %+v", tt.name, i, got, want)
			}
		}
	}
}

func TestPortScenarios(t *testing.T) {
	// Node in line with a port: b lies under the center of the cell r, and
	// the edge starts one point below that cell.
	res := layoutResolved(t, `digraph { a [shape=plaintext, label=`+twoPorts+`]; a:r -> b }`)
	n, e := nodesOf(res), edgeOf(t, res, "a", "b")
	if !approx(n["b"].X-n["a"].X, 20) || !approx(e.Points[0].X, n["a"].X+20) || !approx(e.Points[0].Y, n["a"].Y-16) {
		t.Errorf("node in line with a port: a %v, b %v, edge from %v", n["a"], n["b"], e.Points[0])
	}

	// Order of the ports, and the compromise of the reference: a at 68
	// points, b at 99 and c at 27.
	res = layoutResolved(t, `digraph { a [shape=plaintext, label=`+twoPorts+`]; a:r -> b; a:l -> c }`)
	n = nodesOf(res)
	if !(n["c"].X < n["b"].X) || !approx(n["a"].X, 68) || !approx(n["b"].X, 99) || !approx(n["c"].X, 27) {
		t.Errorf("order of the ports: a %v, b %v, c %v", n["a"].X, n["b"].X, n["c"].X)
	}

	// A flat edge between ports goes straight from the side of one cell to
	// the side of the other.
	grid := `<<TABLE BORDER="0" CELLBORDER="0" CELLSPACING="0" CELLPADDING="0"><TR><TD></TD><TD FIXEDSIZE="TRUE" WIDTH="1" HEIGHT="5"></TD><TD></TD></TR><TR><TD FIXEDSIZE="TRUE" WIDTH="20" HEIGHT="1"></TD><TD FIXEDSIZE="TRUE" WIDTH="40" HEIGHT="20" PORT="h"></TD><TD FIXEDSIZE="TRUE" WIDTH="20" HEIGHT="1"></TD></TR><TR><TD></TD><TD FIXEDSIZE="TRUE" WIDTH="1" HEIGHT="5"></TD><TD></TD></TR></TABLE>>`
	res = layoutResolved(t, `digraph { a [shape=plaintext, label=`+grid+`]; b [shape=plaintext, label=`+grid+`]; a:h -> b:h [minlen=0, arrowhead=none] }`)
	n, e = nodesOf(res), edgeOf(t, res, "a", "b")
	first, last := e.Points[0], e.Points[len(e.Points)-1]
	if !approx(n["a"].Y, n["b"].Y) || !approx(first.X, n["a"].X+20) || !approx(last.X, n["b"].X-20) {
		t.Errorf("flat edge between ports: a %v, b %v, edge %v", n["a"], n["b"], e.Points)
	}
	for _, p := range e.Points {
		if !approx(p.Y, n["a"].Y) {
			t.Errorf("flat edge between ports is not straight: %v", e.Points)
			break
		}
	}

	// In rankdir=LR, the edge leaves the right side of the cell at its
	// vertical center.
	res = layoutResolved(t, `digraph { rankdir=LR; a [shape=plaintext, label=`+stacked+`]; a:b -> b }`)
	n, e = nodesOf(res), edgeOf(t, res, "a", "b")
	if !approx(e.Points[0].X, n["a"].X+21) || !approx(e.Points[0].Y, n["a"].Y-10) {
		t.Errorf("left to right: a %v, edge from %v", n["a"], e.Points[0])
	}
}

func TestUnconstrainedCellCurve(t *testing.T) {
	const single = `<<TABLE BORDER="0" CELLBORDER="0" CELLSPACING="0" CELLPADDING="0"><TR><TD FIXEDSIZE="TRUE" WIDTH="40" HEIGHT="28" PORT="p"></TD></TR></TABLE>>`
	_, es := edgesOf(t, `digraph { a [shape=plaintext, label=`+single+`]; a:p -> b [dir=none] }`)
	checkCubic(t, es[0].Points, [4]Point{{28, 76.161}, {28, 64.952}, {28, 48.59}, {28, 36.242}})
	const grid = `<<TABLE BORDER="0" CELLBORDER="0" CELLSPACING="0" CELLPADDING="0"><TR><TD></TD><TD></TD><TD></TD></TR><TR><TD></TD><TD FIXEDSIZE="TRUE" WIDTH="40" HEIGHT="20" PORT="p"></TD><TD></TD></TR><TR><TD></TD><TD></TD><TD></TD></TR></TABLE>>`
	_, es = edgesOf(t, `digraph { node [shape=plaintext, label=`+grid+`]; a:p -> b:p [dir=none] }`)
	checkCubic(t, es[0].Points, [4]Point{{28, 80.134}, {28, 66.596}, {28, 40.937}, {28, 27.575}})
}

func TestExposedCellCurve(t *testing.T) {
	for _, tt := range []struct {
		dir, table, edge string
		want             [4]Point
	}{
		{"TB", twoPorts, "a:r -> b", [4]Point{{78, 75}, {78, 61.972}, {78, 47.24}, {78, 36.156}}},
		{"BT", twoPorts, "b -> a:r", [4]Point{{78, 36.156}, {78, 47.24}, {78, 61.972}, {78, 75}}},
		{"LR", stacked, "a:b -> b", [4]Point{{49, 19}, {63.135, 19}, {78.9, 19}, {91.788, 19}}},
		{"RL", stacked, "b -> a:b", [4]Point{{91.788, 19}, {78.9, 19}, {63.135, 19}, {49, 19}}},
	} {
		res := layoutResolved(t, `digraph { rankdir=`+tt.dir+`; a [shape=plaintext, label=`+tt.table+`]; `+tt.edge+` [arrowhead=none] }`)
		checkCubic(t, res.Edges[0].Points, tt.want)
	}
}

func TestPlainCellAttachments(t *testing.T) {
	for _, tt := range []struct {
		dir, tail string
		want      Point
	}{
		{"TB", "a:r", Point{20, -15}},
		{"BT", "a:r", Point{20, 15}},
		{"LR", "a:r", Point{50, 0}},
		{"RL", "a:r", Point{20, -16}},
		{"TB", "a", Point{0, -14.885}},
	} {
		res := layoutResolved(t, `digraph { rankdir=`+tt.dir+`; a [shape=plain label=`+twoPorts+`]; `+tt.tail+` -> b [arrowhead=none] }`)
		a := nodesOf(res)["a"]
		got := sub(res.Edges[0].Points[0], Point{a.X, a.Y})
		if a.W != 100 || a.H != 30 || dist(got, tt.want) > 0.01 {
			t.Errorf("%s %s: node %g by %g, attachment %v, want %v", tt.dir, tt.tail, a.W, a.H, got, tt.want)
		}
	}
	// A taller neighbor leaves room for the usual extra point.
	res := layoutResolved(t, `digraph { a [shape=plain label=`+twoPorts+`]; {rank=same; a; x [height=2]} a:r -> b [arrowhead=none] }`)
	if dy := nodesOf(res)["a"].Y - res.Edges[0].Points[0].Y; !approx(dy, 16) {
		t.Errorf("tall rank: exit %g points below center, want 16", dy)
	}
	res = layoutResolved(t, `digraph { a [shape=plain label=`+twoPorts+`]; b -> a:r [arrowhead=none] }`)
	a, e := nodesOf(res)["a"], res.Edges[0]
	if got := sub(e.HeadEnd, Point{a.X, a.Y}); dist(got, Point{20, 15}) > 0.01 {
		t.Errorf("incoming edge: cell attachment %v, want {20 15}", got)
	}
}

func TestCellAttachments(t *testing.T) {
	for _, tt := range []struct {
		dir, table, edge string
		want             Point
	}{
		{"BT", twoPorts, "a:r -> b", Point{20, 16}},
		{"BT", stacked, "a:t -> b", Point{0, 26}},
		{"BT", stacked, "b -> a:b", Point{0, -26}},
		{"RL", stacked, "a:b -> b", Point{-21, -10}},
		{"RL", stacked, "b -> a:b", Point{21, -10}},
		{"RL", twoPorts, "a:l -> b", Point{-51, 0}},
		{"RL", twoPorts, "b -> a:r", Point{51, 0}},

		// The adjacent cell blocks the side facing the other rank.
		{"BT", stacked, "a:b -> b", Point{21, -10}},
		{"TB", stacked, "b -> a:b", Point{21, -10}},
		{"RL", twoPorts, "a:r -> b", Point{20, -16}},
		{"LR", twoPorts, "b -> a:r", Point{20, -16}},
	} {
		res := layoutResolved(t, `digraph { rankdir=`+tt.dir+`; a [shape=plaintext, label=`+tt.table+`]; `+tt.edge+` [arrowhead=none] }`)
		n, e := nodesOf(res), res.Edges[0]
		a, b := n["a"], n["b"]
		end := e.Points[0]
		if e.Edge.Head.Name == "a" {
			end = e.Points[len(e.Points)-1]
		}
		if got := sub(end, Point{a.X, a.Y}); dist(got, tt.want) > 0.01 {
			t.Errorf("%s %s: cell attachment %v, want %v", tt.dir, tt.edge, got, tt.want)
		}
		if tt.dir == "BT" && tt.table == twoPorts && !(b.Y > a.Y && approx(b.X-a.X, 20)) {
			t.Errorf("BT: a at %g,%g, b at %g,%g", a.X, a.Y, b.X, b.Y)
		}
		if tt.dir == "RL" && tt.table == stacked && !approx(b.Y-a.Y, -10) {
			t.Errorf("RL: a at %g,%g, b at %g,%g", a.X, a.Y, b.X, b.Y)
		}
	}
}
