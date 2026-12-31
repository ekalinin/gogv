// SPDX-License-Identifier: MIT
// Provenance: doc https://graphviz.org/docs/outputs/canon/
// Provenance: doc https://graphviz.org/docs/attrs/_draw_/
// Provenance: observed dot 16.1.0

package output

import (
	"cmp"
	"strconv"
	"strings"

	"github.com/ekalinin/gogv/internal/attrs"
	"github.com/ekalinin/gogv/internal/graph"
	"github.com/ekalinin/gogv/internal/label"
	"github.com/ekalinin/gogv/internal/layout"
)

// Xdot writes the laid-out graph as the reference's -Txdot, -Txdot1.2 and
// -Txdot1.4 do: the dot output with the drawing of each object as xdot
// drawing operations, and version as xdotversion.
func Xdot(res *layout.Result, version string) []byte {
	setLayoutAttrs(res)
	setDrawAttrs(res, version)
	return writeDOT(res.Graph, true)
}

// xdraw builds the drawing operations of one attribute, in the order of
// the svg drawing.
type xdraw struct {
	b strings.Builder
	// width is the pen width that the operations set last.
	width int
}

func newXdraw() *xdraw { return &xdraw{width: 1} }

func (d *xdraw) String() string { return d.b.String() }

// op writes an operation and its fields.
func (d *xdraw) op(fields ...string) {
	for _, f := range fields {
		d.b.WriteString(f)
		d.b.WriteByte(' ')
	}
}

// text writes a string field: its length in bytes, a dash and the string,
// its backslashes doubled as the reference writes them.
func text(s string) string { return strconv.Itoa(len(s)) + " -" + strings.ReplaceAll(s, `\`, `\\`) }

// xdotColor writes a color as the drawing operations do.
func xdotColor(c string) string {
	if strings.HasPrefix(c, "#") {
		return strings.ToLower(c)
	}
	if color, ok := attrs.NamedColor(c); ok {
		return color.X11
	}
	return "#000000"
}

func (d *xdraw) pen(c string)  { d.op("c", text(xdotColor(c))) }
func (d *xdraw) fill(c string) { d.op("C", text(xdotColor(c))) }
func (d *xdraw) style(s string) {
	d.op("S", text(s))
}

// points writes an operation on a list of points.
func (d *xdraw) points(op string, pts []layout.Point) {
	fields := []string{op, strconv.Itoa(len(pts))}
	for _, p := range pts {
		fields = append(fields, svgNumber(p.X), svgNumber(p.Y))
	}
	d.op(fields...)
}

func (d *xdraw) nodeLine(n *layout.NodeResult, l [2]layout.Point) {
	d.lineStyles(n.LineStyles)
	d.pen(n.Color)
	d.points("L", []layout.Point{nodePoint(n, l[0]), nodePoint(n, l[1])})
}

// box writes the polygon of a box from its lower left corner upward and
// around, as svg draws it.
func (d *xdraw) box(op string, x0, y0, x1, y1 float64) {
	d.points(op, []layout.Point{{X: x0, Y: y0}, {X: x0, Y: y1}, {X: x1, Y: y1}, {X: x1, Y: y0}})
}

// label writes a label centered on c: its lines, each with its font and
// color, or the polygons of its table.
func (d *xdraw) label(t layout.Text, c layout.Point, pen string) {
	if t.Table == nil {
		for _, l := range textLines(t, c) {
			just := "0"
			switch l.just {
			case label.Left:
				just = "-1"
			case label.Right:
				just = "1"
			}
			d.op("F", svgNumber(t.FontSize), text(t.FontName))
			d.pen(t.FontColor)
			d.op("T", svgNumber(l.x), svgNumber(l.base), just, svgNumber(t.Face.Width(l.text, t.FontSize)), text(l.text))
		}
		return
	}
	for _, bx := range tableBoxes(t, c, pen) {
		if bx.stroke == "" {
			d.style("solid")
			d.op("c", text("#fffffe00"))
			d.fill(bx.fill)
			d.box("P", bx.x0, bx.y0, bx.x1, bx.y1)
			continue
		}
		if bx.width != d.width {
			d.style("setlinewidth(" + strconv.Itoa(bx.width) + ")")
			d.width = bx.width
		}
		d.style("solid")
		d.pen(bx.stroke)
		d.box("p", bx.x0, bx.y0, bx.x1, bx.y1)
	}
}

// The first outline sets the width. Each line repeats the explicit
// line styles in order, including any return to solid.
func (d *xdraw) stroke(s *layout.DrawingStyle) {
	d.penWidth(s.PenWidth)
	d.lineStyles(s.LineStyles)
}

func (d *xdraw) lineStyles(styles []string) {
	for _, st := range styles {
		d.style(st)
	}
}

// penWidth writes the width of a pen other than 1 point.
func (d *xdraw) penWidth(w float64) {
	if w != 1 {
		d.style("setlinewidth(" + svgNumber(w) + ")")
	}
}

// setDrawAttrs sets the drawing operations of the graph, its clusters, nodes
// and edges as attributes, and xdotversion on the graph.
func setDrawAttrs(res *layout.Result, version string) {
	g := res.Graph
	set := func(d *xdraw, assign func(string)) {
		if s := d.String(); s != "" {
			assign(s)
		}
	}

	bg := newXdraw()
	bg.op("c", text("#fffffe00"))
	bg.fill("#ffffff")
	bg.box("P", 0, 0, res.Width, res.Height)
	g.SetAttr("_draw_", graph.Str(bg.String()))
	if res.Label.Present() {
		d := newXdraw()
		d.label(res.Label, res.LabelPos, "black")
		g.SetAttr("_ldraw_", graph.Str(d.String()))
	}
	g.SetAttr("xdotversion", graph.Str(version))

	for i := range res.Clusters {
		c := &res.Clusters[i]
		if c.Invisible {
			c.Graph.SetAttr("_draw_", graph.Str(""))
			if c.Label.Present() {
				c.Graph.SetAttr("_ldraw_", graph.Str(""))
			}
			continue
		}
		d := newXdraw()
		d.stroke(&c.DrawingStyle)
		d.pen(c.Color)
		op := "p"
		if c.Filled {
			d.fill(c.Fill())
			op = "P"
		}
		d.box(op, c.X0, c.Y0, c.X1, c.Y1)
		c.Graph.SetAttr("_draw_", graph.Str(d.String()))
		if c.Label.Present() {
			d := newXdraw()
			d.label(c.Label, c.LabelPos, c.Color)
			c.Graph.SetAttr("_ldraw_", graph.Str(d.String()))
		}
	}

	for i := range res.Nodes {
		n := &res.Nodes[i]
		if n.Invisible {
			continue
		}
		d := newXdraw()
		if !n.Borderless() || n.Filled {
			d.stroke(&n.DrawingStyle)
		}
		// A filled outline sets its fill color and uses the filled
		// operation, written in upper case but for a Bezier curve.
		filled := func(op string) string {
			if !n.Filled {
				return op
			}
			d.fill(n.Fill())
			if op == "B" {
				return "b"
			}
			return strings.ToUpper(op)
		}
		vertices := func() []layout.Point {
			var pts []layout.Point
			for _, p := range layout.PolygonVertices(n.Shape, n.W, n.H) {
				pts = append(pts, nodePoint(n, p))
			}
			return pts
		}
		switch n.Shape {
		case "ellipse", "oval", "circle", "doublecircle":
			d.pen(n.Color)
			op := filled("e")
			if n.Shape == "doublecircle" {
				r := svgNumber(n.W/2 - layout.DoubleCircleGap)
				d.op(op, svgNumber(n.X), svgNumber(n.Y), r, r)
				d.lineStyles(n.LineStyles)
				d.pen(n.Color)
				op = "e"
			}
			d.op(op, svgNumber(n.X), svgNumber(n.Y), svgNumber(n.W/2), svgNumber(n.H/2))
		case "point":
			d.pen(n.Color)
			d.fill(cmp.Or(n.FillColor, n.Color))
			d.op("E", svgNumber(n.X), svgNumber(n.Y), svgNumber(n.W/2), svgNumber(n.H/2))
		default:
			pen := n.Color
			if n.Borderless() {
				if !n.Filled {
					break
				}
				pen = "transparent"
			}
			d.pen(pen)
			if n.Rounded {
				var pts []layout.Point
				for _, p := range n.RoundedOutline() {
					pts = append(pts, nodePoint(n, p))
				}
				d.points(filled("B"), pts)
				break
			}
			d.points(filled("p"), vertices())
			if n.Shape == "box3d" {
				for _, l := range layout.Box3DLines(n.W, n.H) {
					d.nodeLine(n, l)
				}
			}
		}
		l := newXdraw()
		for i := range n.Fields {
			f := &n.Fields[i]
			if i > 0 {
				d.nodeLine(n, f.Divider)
			}
			l.label(f.Label, nodePoint(n, f.Center()), n.Color)
		}
		set(d, func(s string) { g.SetNodeAttr(n.Node, "_draw_", graph.Str(s)) })
		if n.Label.Present() {
			l.label(n.Label, layout.Point{X: n.X, Y: n.Y}, n.Color)
		}
		if n.XLabel.Present() {
			l.label(n.XLabel, n.XLabelPos, n.Color)
		}
		set(l, func(s string) { g.SetNodeAttr(n.Node, "_ldraw_", graph.Str(s)) })
	}

	for i := range res.Edges {
		e := &res.Edges[i]
		if e.Invisible {
			continue
		}
		setEdge := func(name string, d *xdraw) {
			set(d, func(s string) { g.SetEdgeAttr(e.Edge, name, graph.Str(s)) })
		}
		d := newXdraw()
		if len(e.Points) > 0 {
			d.stroke(&e.DrawingStyle)
			d.pen(e.Color)
			d.points("B", e.Points)
		}
		setEdge("_draw_", d)
		for _, a := range []struct {
			name  string
			arrow layout.Arrow
		}{{"_tdraw_", e.Tail}, {"_hdraw_", e.Head}} {
			if a.arrow.Shape == "" {
				continue
			}
			d := newXdraw()
			d.penWidth(e.PenWidth)
			d.style("solid")
			d.pen(e.Color)
			op := "P"
			if a.arrow.Shape == "empty" {
				op = "p"
			} else {
				d.fill(e.Color)
			}
			d.points(op, layout.ArrowPolygon(a.arrow))
			setEdge(a.name, d)
		}
		pen := e.Color
		l := newXdraw()
		for _, lb := range []struct {
			t layout.Text
			c layout.Point
		}{{e.Label, e.LabelPos}, {e.XLabel, e.XLabelPos}} {
			if lb.t.Present() {
				l.label(lb.t, lb.c, pen)
			}
		}
		setEdge("_ldraw_", l)
		for _, lb := range []struct {
			name string
			t    layout.Text
			c    layout.Point
		}{{"_hldraw_", e.HeadLabel, e.HeadLabelPos}, {"_tldraw_", e.TailLabel, e.TailLabelPos}} {
			if lb.t.Present() {
				d := newXdraw()
				d.label(lb.t, lb.c, pen)
				setEdge(lb.name, d)
			}
		}
	}
}
