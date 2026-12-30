// SPDX-License-Identifier: MIT
// Provenance: observed dot 16.1.0

package layout

import (
	"math"
	"testing"
)

func edgeOf(t *testing.T, res *Result, tail, head string) EdgeResult {
	t.Helper()
	for _, e := range res.Edges {
		if e.Edge.Tail.Name == tail && e.Edge.Head.Name == head {
			return e
		}
	}
	t.Fatalf("no edge %s -> %s", tail, head)
	return EdgeResult{}
}

const gopumlTable = `<<TABLE BGCOLOR="#000009" FIXEDSIZE="TRUE" WIDTH="57" HEIGHT="17"><TR><TD></TD></TR></TABLE>>`

func TestEscapesInAnEdgeLabel(t *testing.T) {
	res := layoutResolved(t, `digraph G { a -> b [label="\T to \H"]; b -> c [label="\E in \G"] }`)
	for _, tt := range []struct{ tail, head, want string }{{"a", "b", "a to b"}, {"b", "c", "b->c in G"}} {
		e := edgeOf(t, res, tt.tail, tt.head)
		if len(e.Label.Lines) != 1 || e.Label.Lines[0].Text != tt.want || e.LabelText != tt.want {
			t.Errorf("%s -> %s: label %+v, text %q, want %q", tt.tail, tt.head, e.Label.Lines, e.LabelText, tt.want)
		}
	}
}

func TestBorderlessTableSize(t *testing.T) {
	const table = `<<TABLE BORDER="0" CELLBORDER="0" CELLSPACING="0" CELLPADDING="0"><TR><TD FIXEDSIZE="TRUE" WIDTH="18" HEIGHT="11"></TD></TR></TABLE>>`
	nodes := layoutOf(t, `digraph { node [label=`+table+` width=2 height=1]; a [shape=plain]; b [shape=none] }`)
	if a := nodes["a"]; a.W != 18 || a.H != 11 {
		t.Errorf("plain table: %g by %g", a.W, a.H)
	}
	if b := nodes["b"]; b.W != 144 || b.H != 72 {
		t.Errorf("none table: %g by %g", b.W, b.H)
	}
}

func TestTableLabelSizes(t *testing.T) {
	res := layoutResolved(t, `digraph { z [shape=rect, width=.01, height=.01, label=<<TABLE BGCOLOR="#000007" FIXEDSIZE="TRUE" WIDTH="18" HEIGHT="11"><TR><TD></TD></TR></TABLE>>] }`)
	if n := nodesOf(res)["z"]; !approx(n.W, 34) || !approx(n.H, 19) {
		t.Errorf("node sized by its table: %v x %v, want 34 x 19", n.W, n.H)
	}
	res = layoutResolved(t, "digraph { a -> b [label="+gopumlTable+"] }")
	if e := edgeOf(t, res, "a", "b"); e.Label.Table == nil || !approx(e.Label.Width, 57) || !approx(e.Label.Height, 17) || !approx(e.LabelPos.X-e.Label.Width/2, nodesOf(res)["a"].X) {
		t.Errorf("edge label table: %+v at %v", e.Label, e.LabelPos)
	}
	res = layoutResolved(t, `digraph { a -> b [label=<<TABLE WIDTH="30" HEIGHT="10"><TR><TD></TD></TR></TABLE>>]; a -> c [label=<<TABLE FIXEDSIZE="TRUE" WIDTH="30" HEIGHT="10"><TR><TD></TD></TR></TABLE>>] }`)
	if e := edgeOf(t, res, "a", "b"); !approx(e.Label.Width, 30) || !approx(e.Label.Height, 12) {
		t.Errorf("table smaller than its cell: %v x %v, want 30 x 12", e.Label.Width, e.Label.Height)
	}
	if e := edgeOf(t, res, "a", "c"); !approx(e.Label.Width, 30) || !approx(e.Label.Height, 10) {
		t.Errorf("fixed table smaller than its cell: %v x %v, want 30 x 10", e.Label.Width, e.Label.Height)
	}
	res = layoutResolved(t, `digraph { subgraph cluster6 { label=<<TABLE BGCOLOR="#000007" FIXEDSIZE="TRUE" WIDTH="51" HEIGHT="11"><TR><TD></TD></TR></TABLE>>; a [shape=rect, label="", width=1, height=0.5] } }`)
	if c := clusterOf(t, res, "cluster6"); !approx(c.X1-c.X0, 88) || !approx(c.Y1-c.Y0, 71) || !approx(c.LabelPos.X, (c.X0+c.X1)/2) {
		t.Errorf("table label of a cluster: box %v x %v, label at %v", c.X1-c.X0, c.Y1-c.Y0, c.LabelPos)
	}
}

// The edge label scenarios of the dot-layout spec.
func TestEdgeLabelScenarios(t *testing.T) {
	res := layoutResolved(t, `digraph { a -> b [label="x"] }`)
	n, e := nodesOf(res), edgeOf(t, res, "a", "b")
	plain := nodesOf(layoutResolved(t, "digraph { a -> b }"))
	if left := e.LabelPos.X - e.Label.Width/2; !approx(left, n["a"].X) || !(e.LabelPos.Y < n["a"].Y && e.LabelPos.Y > n["b"].Y) ||
		!(n["a"].Y-n["b"].Y > plain["a"].Y-plain["b"].Y) {
		t.Errorf("label beside the edge: label at %v, a %v, b %v", e.LabelPos, n["a"].Y, n["b"].Y)
	}

	n = nodesOf(layoutResolved(t, `digraph { a -> b [label="x"]; c -> d }`))
	if !approx(n["a"].Y, n["c"].Y) || !approx(n["b"].Y, n["d"].Y) {
		t.Errorf("ranks of the other edges: a %v c %v, b %v d %v", n["a"].Y, n["c"].Y, n["b"].Y, n["d"].Y)
	}

	e = edgeOf(t, layoutResolved(t, `digraph { a -> b [label="x", fontname="Helvetica", fontsize=20, fontcolor="#FF0000"] }`), "a", "b")
	if e.Label.FontName != "Helvetica" || e.Label.FontSize != 20 || e.Label.FontColor != "#FF0000" {
		t.Errorf("font of an edge label: %+v", e.Label)
	}

	res = layoutResolved(t, `digraph { rankdir=LR; a -> b [label="x"] }`)
	n, e = nodesOf(res), edgeOf(t, res, "a", "b")
	if !(e.LabelPos.Y-e.Label.Height/2 >= n["a"].Y-0.5) || !(e.LabelPos.X > n["a"].X && e.LabelPos.X < n["b"].X) {
		t.Errorf("left to right: label at %v, a %v, b %v", e.LabelPos, n["a"], n["b"])
	}

	res = layoutResolved(t, `digraph { a -> b [label="x"]; a -> b [label="y"] }`)
	x, y := res.Edges[0], res.Edges[1]
	if approx(x.LabelPos.X, y.LabelPos.X) || len(x.Points) == len(y.Points) && approx(x.Points[1].X, y.Points[1].X) {
		t.Errorf("two labeled edges: labels at %v and %v", x.LabelPos, y.LabelPos)
	}
}

func TestFlatAndLoopLabels(t *testing.T) {
	res := layoutResolved(t, `digraph { a -> b [minlen=0, label="flat"] }`)
	n, e := nodesOf(res), edgeOf(t, res, "a", "b")
	plain := nodesOf(layoutResolved(t, `digraph { a -> b [minlen=0] }`))
	if !(e.LabelPos.Y > n["a"].Y) || !(e.LabelPos.X > n["a"].X && e.LabelPos.X < n["b"].X) || !(n["b"].X-n["a"].X > plain["b"].X-plain["a"].X) {
		t.Errorf("flat edge: label at %v, a %v, b %v", e.LabelPos, n["a"], n["b"])
	}
	// Spec scenario "Flat edge from a port": the label is 8.5 points higher
	// than without the port, within a point, and the drawing is higher.
	table := `a [shape=plaintext, label=<<TABLE><TR><TD PORT="p" WIDTH="40" HEIGHT="30"></TD></TR></TABLE>>]`
	withPort := layoutResolved(t, `digraph { `+table+`; a:p -> b [minlen=0, label="L"] }`)
	without := layoutResolved(t, `digraph { `+table+`; a -> b [minlen=0, label="L"] }`)
	lp, lw := edgeOf(t, withPort, "a", "b").LabelPos, edgeOf(t, without, "a", "b").LabelPos
	if d := lp.Y - lw.Y; math.Abs(d-8.5) > 1 || !(withPort.Height > without.Height) {
		t.Errorf("flat edge from a port: label %g points higher, drawing %g against %g", d, withPort.Height, without.Height)
	}

	res = layoutResolved(t, `digraph { a -> a [label="loop"] }`)
	e = edgeOf(t, res, "a", "a")
	var far float64
	for _, p := range e.Points {
		far = max(far, p.X)
	}
	if !approx(e.LabelPos.X-e.Label.Width/2, far) {
		t.Errorf("loop: label at %v, loop reaches %v", e.LabelPos, far)
	}
}

// The reference bends a labeled edge from an interior port around the
// label. Its clearance changes with nodesep and rotates with the layout.
func TestFlatLabelAtInteriorPort(t *testing.T) {
	const table = `a [shape=plaintext label=<<TABLE BORDER="0" CELLBORDER="0" CELLSPACING="0" CELLPADDING="0">
		<TR><TD></TD><TD HEIGHT="20"></TD><TD></TD></TR>
		<TR><TD></TD><TD PORT="p" WIDTH="26" HEIGHT="20"></TD><TD></TD></TR>
		<TR><TD></TD><TD></TD><TD></TD></TR></TABLE>>]`
	const edge = `a:p -> b [minlen=0 arrowhead=none label=<<TABLE FIXEDSIZE="TRUE" WIDTH="48" HEIGHT="16"><TR><TD></TD></TR></TABLE>>]`
	for _, tt := range []struct {
		name, attrs string
		lr          bool
		offset      float64
	}{
		{"spline", "nodesep=0.25", false, -22},
		{"polyline", "nodesep=0.5; splines=polyline", false, -36},
		{"left to right", "nodesep=0.5; rankdir=LR", true, -52},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res := layoutResolved(t, "digraph { "+tt.attrs+"; "+table+"; "+edge+" }")
			a, e := nodesOf(res)["a"], edgeOf(t, res, "a", "b")
			offset := e.LabelPos.Y - a.Y
			if tt.lr {
				offset = e.LabelPos.X - a.X
			}
			if !approx(offset, tt.offset) {
				t.Errorf("label offset %g, want %g", offset, tt.offset)
			}
			// At least one interior knot touches a corner. Checking the
			// label alone would also accept a straight edge past it.
			for i := 3; i+1 < len(e.Points); i += 3 {
				d := sub(e.Points[i], e.LabelPos)
				if approx(math.Abs(d.X), half(e.Label.Width)) && approx(math.Abs(d.Y), half(e.Label.Height)) {
					return
				}
			}
			t.Errorf("curve %v misses label corners at %v", e.Points, e.LabelPos)
		})
	}
}

func TestExternalLabelScenarios(t *testing.T) {
	res := layoutResolved(t, `digraph { a [xlabel="X"] }`)
	a := nodesOf(res)["a"]
	if !(a.XLabelPos.X < a.X-a.W/2) || !(a.XLabelPos.Y > a.Y+a.H/2) || !(res.Width > a.W) {
		t.Errorf("node xlabel: at %v, node %v, drawing %v", a.XLabelPos, a, res.Width)
	}

	res = layoutResolved(t, `digraph { a -> b [headlabel="H", taillabel="T"] }`)
	n, e := nodesOf(res), edgeOf(t, res, "a", "b")
	plain := nodesOf(layoutResolved(t, "digraph { a -> b }"))
	if !approx(n["a"].Y, plain["a"].Y) || !approx(n["b"].Y, plain["b"].Y) || !(e.HeadLabelPos.Y < e.TailLabelPos.Y) ||
		!(e.HeadLabelPos.Y-e.HeadLabel.Height/2 >= n["b"].Y+n["b"].H/2-0.5) || !(e.TailLabelPos.Y+e.TailLabel.Height/2 <= n["a"].Y-n["a"].H/2+0.5) {
		t.Errorf("head and tail labels: H at %v, T at %v, a %v, b %v", e.HeadLabelPos, e.TailLabelPos, n["a"], n["b"])
	}

	res = layoutResolved(t, `digraph { a -> b [xlabel="X"] }`)
	n, e = nodesOf(res), edgeOf(t, res, "a", "b")
	if !(e.XLabelPos.Y < n["a"].Y && e.XLabelPos.Y > n["b"].Y) || !approx(n["a"].Y, plain["a"].Y) {
		t.Errorf("edge xlabel: at %v, a %v, b %v", e.XLabelPos, n["a"], n["b"])
	}
}

func TestSameTail(t *testing.T) {
	res := layoutResolved(t, `digraph { a -> b [sametail=t]; a -> c [sametail=t]; a -> d }`)
	b, c, d := edgeOf(t, res, "a", "b").Points[0], edgeOf(t, res, "a", "c").Points[0], edgeOf(t, res, "a", "d").Points[0]
	if !approx(b.X, c.X) || !approx(b.Y, c.Y) || approx(b.X, d.X) && approx(b.Y, d.Y) {
		t.Errorf("shared tail point: %v %v %v", b, c, d)
	}
}

func TestRecordGeometry(t *testing.T) {
	for _, tc := range []struct {
		src      string
		w, h     float64
		dividers [][2]Point
	}{
		{`digraph { a [shape=record, label="{ a | b | c }"] }`, 54, 75.4, [][2]Point{
			{{0, 50.1}, {54, 50.1}}, {{0, 25.3}, {54, 25.3}},
		}},
		{`digraph { rankdir=LR; a [shape=record, label="{ a | b | c }"] }`, 67.428, 37, [][2]Point{
			{{22.214, 0.7}, {22.214, 36.5}}, {{45.214, 0.7}, {45.214, 36.5}},
		}},
		{`digraph { a [shape=record, label="left|{top|bottom}|right"] }`, 132.77, 50.6, [][2]Point{
			{{34.655, 0.5}, {34.655, 50.1}}, {{34.655, 25.3}, {90.324, 25.3}}, {{90.324, 0.5}, {90.324, 50.1}},
		}},
		{`digraph { a [width=2,height=1,shape=record,label="a|b|c"] }`, 144, 73, [][2]Point{
			{{47.214, 0.5}, {47.214, 72.5}}, {{96.214, 0.5}, {96.214, 72.5}},
		}},
	} {
		n := layoutOf(t, tc.src)["a"]
		if !approx(n.W, tc.w) || !approx(n.H, tc.h) || len(n.Fields) != len(tc.dividers)+1 {
			t.Errorf("%s: got %g by %g with %d fields", tc.src, n.W, n.H, len(n.Fields))
			continue
		}
		for i, line := range tc.dividers {
			for j, want := range line {
				if got := add(Point{n.X, n.Y}, n.Fields[i+1].Divider[j]); dist(got, want) > 0.01 {
					t.Errorf("%s: divider %d point %d = %v, want %v", tc.src, i, j, got, want)
				}
			}
		}
	}
}

func TestRecordEdge(t *testing.T) {
	r := layoutResolved(t, `digraph { a [shape=diamond,label="node2"]; b [shape=record,style=rounded,label="{a|b|c}"]; a -> b }`)
	b := nodesOf(r)["b"]
	tip := edgeOf(t, r, "a", "b").Head.Tip
	// The reference clips at y = 75.249, just inside the record's top.
	if !approx(tip.X, b.X) || !approx(tip.Y-arrowMiter, 75.249) || !approx(b.Y+b.H/2, 75.4) {
		t.Errorf("arrow tip = %v, box top = %g", tip, b.Y+b.H/2)
	}
}

func TestRecordFallback(t *testing.T) {
	nodes := layoutOf(t, `digraph { node [shape=record]; a [label="<p>a"]; b [label="x|{y"]; c [label=<<TABLE><TR><TD></TD></TR></TABLE>>]; d [shape=Mrecord] }`)
	for name, n := range nodes {
		if n.Shape != "ellipse" || len(n.Fields) != 0 || !n.Label.Present() {
			t.Errorf("%s: got %s with %d fields, want ellipse with a label", name, n.Shape, len(n.Fields))
		}
	}
}

func TestRecordDirections(t *testing.T) {
	fields := func(dir string) []RecordField {
		n := layoutOf(t, `digraph { rankdir=`+dir+`; a [shape=record, label="A|{B|C}"] }`)["a"]
		if len(n.Fields) != 3 {
			t.Fatalf("%s: got %d fields, want 3", dir, len(n.Fields))
		}
		return n.Fields
	}
	for _, pair := range [][2]string{{"TB", "BT"}, {"LR", "RL"}} {
		f, r := fields(pair[0]), fields(pair[1])
		for i := range f {
			if f[i].LowerLeft != r[i].LowerLeft || f[i].UpperRight != r[i].UpperRight || f[i].Divider != r[i].Divider {
				t.Errorf("%s and %s differ at field %d", pair[0], pair[1], i)
			}
		}
		a, b, c := r[0].Center(), r[1].Center(), r[2].Center()
		if pair[1] == "BT" && !(a.X < b.X && b.Y > c.Y) || pair[1] == "RL" && !(a.Y > b.Y && b.X < c.X) {
			t.Errorf("%s: fields at %v, %v, %v", pair[1], a, b, c)
		}
	}
}

func TestEdgeLabelDirections(t *testing.T) {
	// Centers and drawing sizes from the reference, in points. Flat
	// labels can extend outside the box, which stays the size of the rank.
	for _, tt := range []struct {
		dir, edge string
		pos, size Point
	}{
		{"TB", `a -> b [label="edge"]`, Point{40.214, 62.4}, Point{54, 124.8}},
		{"BT", `a -> b [label="edge"]`, Point{40.214, 62.4}, Point{54, 124.8}},
		{"LR", `a -> b [label="edge"]`, Point{85.214, 26.4}, Point{170.43, 36}},
		{"RL", `a -> b [label="edge"]`, Point{85.214, 26.4}, Point{170.43, 36}},
		{"TB", `a -> b [minlen=0, label="flat"]`, Point{72.5, 29.4}, Point{145, 36}},
		{"BT", `a -> b [minlen=0, label="flat"]`, Point{72.5, 6.6}, Point{145, 36}},
		{"LR", `a -> b [minlen=0, label="flat"]`, Point{15.6, 53.5}, Point{54, 107}},
		{"RL", `a -> b [minlen=0, label="flat"]`, Point{38.4, 53.5}, Point{54, 107}},
		{"TB", `a -> a [label="loop"]`, Point{84.445, 18}, Point{96.89, 36}},
		{"BT", `a -> a [label="loop"]`, Point{84.445, 18}, Point{96.89, 36}},
		{"LR", `a -> a [label="loop"]`, Point{27, 62.4}, Point{54, 70.8}},
		{"RL", `a -> a [label="loop"]`, Point{27, 62.4}, Point{54, 70.8}},
	} {
		res := layoutResolved(t, "digraph { rankdir="+tt.dir+"; "+tt.edge+" }")
		pos, size := res.Edges[0].LabelPos, Point{res.Width, res.Height}
		if dist(pos, tt.pos) > 0.01 || dist(size, tt.size) > 0.01 {
			t.Errorf("%s %s: label at %v in %v, want %v in %v", tt.dir, tt.edge, pos, size, tt.pos, tt.size)
		}
	}
}

func TestExternalLabelDirections(t *testing.T) {
	for _, tt := range []struct {
		dir  string
		x, y float64 // preferred corner relative to the anchor
	}{
		{"TB", -1, 1}, {"BT", -1, -1}, {"LR", -1, -1}, {"RL", 1, -1},
	} {
		layout := func(body string) *Result {
			return layoutResolved(t, "digraph { rankdir="+tt.dir+"; "+body+" }")
		}
		res := layout(`a [xlabel="X"]`)
		a := res.Nodes[0]
		want := Point{a.X + tt.x*(a.W+a.XLabel.Width)/2, a.Y + tt.y*(a.H+a.XLabel.Height)/2}
		if dist(a.XLabelPos, want) > 0.01 || !approx(res.Width, a.W+a.XLabel.Width) || !approx(res.Height, a.H+a.XLabel.Height) {
			t.Errorf("%s: node xlabel at %v in %g by %g, want %v", tt.dir, a.XLabelPos, res.Width, res.Height, want)
		}

		e := layout(`a -> b [xlabel="ext"]`).Edges[0]
		want = add(e.middle, Point{tt.x * e.XLabel.Width / 2, tt.y * e.XLabel.Height / 2})
		if dist(e.XLabelPos, want) > 0.01 {
			t.Errorf("%s: edge xlabel at %v, want %v", tt.dir, e.XLabelPos, want)
		}

		ends := layout(`a -> b [headlabel="hh", taillabel="tt"]`).Edges[0]
		if dist(ends.HeadLabelPos, ends.HeadEnd) >= dist(ends.HeadLabelPos, ends.TailEnd) ||
			dist(ends.TailLabelPos, ends.TailEnd) >= dist(ends.TailLabelPos, ends.HeadEnd) {
			t.Errorf("%s: head at %v, tail at %v", tt.dir, ends.HeadLabelPos, ends.TailLabelPos)
		}

		// With all three labels the first corner at the midpoint is
		// taken. The xlabel moves to the other side of the edge.
		res = layout(`a -> b [headlabel="hh", taillabel="tt", xlabel="ext"]`)
		e = res.Edges[0]
		box := centered(e.XLabelPos, e.XLabel)
		moved := e.XLabelPos.X > e.middle.X
		if tt.dir == "LR" || tt.dir == "RL" {
			moved = e.XLabelPos.Y > e.middle.Y
		}
		if !moved || e.HeadLabelPos != ends.HeadLabelPos || e.TailLabelPos != ends.TailLabelPos ||
			box.overlaps(centered(e.HeadLabelPos, e.HeadLabel)) || box.overlaps(centered(e.TailLabelPos, e.TailLabel)) ||
			overlapsNode(res, box) {
			t.Errorf("%s: head at %v, tail at %v, xlabel at %v", tt.dir, e.HeadLabelPos, e.TailLabelPos, e.XLabelPos)
		}
	}
}
