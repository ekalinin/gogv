// SPDX-License-Identifier: MIT
// Provenance: paper Dobkin, Gansner, Koutsofios, North 1997, Implementing a General-Purpose Edge Router
// Provenance: paper Gansner, Koutsofios, North, Vo 1993, A Technique for Drawing Directed Graphs, section 5
// Provenance: observed dot 16.1.0

package layout

import (
	"cmp"
	"math"
	"slices"

	"github.com/ekalinin/gogv/internal/graph"
)

// The arrowheads of the arrow shapes documentation, in points at
// arrowsize 1.
const (
	arrowLength    = 10
	arrowHalfWidth = 3.5
)

// arrowMiter is how far the reference keeps the tip of an arrowhead from
// the end of its edge, so that the stroke of the tip does not reach into
// the node: half the pen width over the sine of half the tip angle.
var arrowMiter = 0.5 * hypot(arrowLength, arrowHalfWidth) / arrowHalfWidth

// PolygonVertices returns the outline of a polygonal shape relative to its
// center, y growing upward, in the order the reference writes them.
func PolygonVertices(shape string, w, h float64) []Point {
	hw, hh := half(w), half(h)
	switch shape {
	case "box", "rect", "rectangle", "plaintext", "plain", "none":
		return []Point{{hw, hh}, {-hw, hh}, {-hw, -hh}, {hw, -hh}}
	case "record":
		hh = half(h - 1)
		return []Point{{-hw, -hh}, {-hw, hh}, {hw, hh}, {hw, -hh}}
	case "box3d":
		// A box whose upper left and lower right corners are cut by its
		// depth.
		d := float64(box3dDepth)
		return []Point{{hw, hh}, {-hw + d, hh}, {-hw, hh - d}, {-hw, -hh}, {hw - d, -hh}, {hw, -hh + d}}
	case "note":
		f := float64(6 * detailScale(w, h))
		return []Point{{hw - f, hh}, {-hw, hh}, {-hw, -hh}, {hw, -hh}, {hw, hh - f}}
	case "folder":
		s := detailScale(w, h)
		top := hh + float64(4*s)
		return []Point{{hw, hh}, {hw - float64(3*s), top}, {hw - float64(24*s), top},
			{hw - float64(27*s), hh}, {-hw, hh}, {-hw, -hh}, {hw, -hh}}
	case "component":
		t, y1, y2 := componentTab(w, h)
		outer := -hw - t
		return []Point{{hw, hh}, {-hw, hh},
			{-hw, y1}, {outer, y1}, {outer, y2}, {-hw, y2},
			{-hw, -y2}, {outer, -y2}, {outer, -y1}, {-hw, -y1},
			{-hw, -hh}, {hw, -hh}}
	case "diamond":
		return []Point{{0, hh}, {-hw, 0}, {0, -hh}, {hw, 0}}
	case "hexagon":
		return []Point{{hw, 0}, {hw / 2, hh}, {-hw / 2, hh}, {-hw, 0}, {-hw / 2, -hh}, {hw / 2, -hh}}
	case "octagon":
		k := math.Sqrt2 - 1 // tan(pi/8)
		kw, kh := float64(k*hw), float64(k*hh)
		return []Point{{hw, -kh}, {hw, kh}, {kw, hh}, {-kw, hh}, {-hw, kh}, {-hw, -kh}, {-kw, -hh}, {kw, -hh}}
	}
	return nil
}

// box3dDepth is the depth of a box3d node, in points, whatever its size.
const box3dDepth = 4

// The folded corner and tabs shrink with the shorter side below 36 points.
func detailScale(w, h float64) float64 { return min(w, h, 36) / 36 }

// Each tab straddles the left side. The lower tab mirrors the upper one.
func componentTab(w, h float64) (reach, top, bottom float64) {
	reach = float64(4 * detailScale(w, h))
	return reach, half(h) - reach, half(h) - float64(2*reach)
}

// PolygonLines returns the open strokes inside a polygon in the same
// coordinates as PolygonVertices.
func PolygonLines(shape string, w, h float64) [][]Point {
	hw, hh := half(w), half(h)
	switch shape {
	case "box3d":
		corner := Point{hw - box3dDepth, hh - box3dDepth}
		return [][]Point{{corner, {-hw, hh - box3dDepth}}, {corner, {hw - box3dDepth, -hh}}, {corner, {hw, hh}}}
	case "note":
		f := float64(6 * detailScale(w, h))
		corner := Point{hw - f, hh - f}
		return [][]Point{{{corner.X, hh}, corner}, {{hw, corner.Y}, corner}}
	case "component":
		t, y1, y2 := componentTab(w, h)
		inner := -hw + t
		return [][]Point{
			{{-hw, y1}, {inner, y1}, {inner, y2}, {-hw, y2}},
			{{-hw, -y2}, {inner, -y2}, {inner, -y1}, {-hw, -y1}},
		}
	}
	return nil
}

// CornerRadius is the radius of the corners of a rounded rectangle: a
// third of its smaller side, at most 12 points.
func CornerRadius(w, h float64) float64 { return min(12, min(w, h)/3) }

// RoundedOutline returns a closed cubic path in the order of the polygon
// vertices. Each side is a straight cubic. At a corner the controls lie
// halfway between the ends of the curve and the original vertex.
func (n *NodeResult) RoundedOutline() []Point {
	v := PolygonVertices(n.Shape, n.W, n.H)
	r := CornerRadius(n.W, n.H)
	if n.Shape == "record" {
		// A rounded record starts along the bottom rather than the left.
		v[1], v[3] = v[3], v[1]
		r = CornerRadius(n.W, n.H-1)
	}
	if n.Shape == "diamond" {
		r = min(12, dist(v[0], v[1])/3)
	}
	pts := make([]Point, 0, 1+6*len(v))
	for i, a := range v {
		b := v[(i+1)%len(v)]
		c := v[(i+2)%len(v)]
		d := scale(normalize(sub(b, a)), r)
		start, end := add(a, d), sub(b, d)
		next := add(b, scale(normalize(sub(c, b)), r))
		if i == 0 {
			pts = append(pts, start)
		}
		pts = append(pts, start, end, end, lerp(end, b, 0.5), lerp(next, b, 0.5), next)
	}
	return pts
}

// insideShape reports whether a point, relative to the center of a node in
// the final orientation, is inside the node's outline.
func insideShape(n *NodeResult, d Point) bool {
	// Label clearance only accounts for strokes beyond the default width.
	extra := n.layoutWidth() - 1
	if n.Borderless() {
		extra = 0
	}
	return insideOutline(n, d, n.W+extra, n.H+extra)
}

func insideOutline(n *NodeResult, d Point, w, h float64) bool {
	hw, hh := half(w), half(h)
	if hw <= 0 || hh <= 0 {
		return false
	}
	if isElliptic(n.Shape) {
		x, y := d.X/hw, d.Y/hh
		return float64(x*x)+float64(y*y) <= 1
	}
	switch n.Shape {
	case "box", "rect", "rectangle", "plaintext", "plain", "none":
		if math.Abs(d.X) > hw || math.Abs(d.Y) > hh {
			return false
		}
		if !n.Rounded || n.Borderless() {
			return true
		}
		// Outside the quarter circle of a rounded corner.
		r := CornerRadius(w, h)
		cx, cy := math.Abs(d.X)-(hw-r), math.Abs(d.Y)-(hh-r)
		return cx <= 0 || cy <= 0 || float64(cx*cx)+float64(cy*cy) <= float64(r*r)
	case "record", "note", "folder", "component":
		// The fold and tabs affect only the drawing.
		return math.Abs(d.X) <= hw && math.Abs(d.Y) <= hh
	case "diamond":
		return math.Abs(d.X)/hw+math.Abs(d.Y)/hh <= 1
	}
	vs := PolygonVertices(n.Shape, w, h)
	for i := range vs {
		// Counterclockwise outline: the point must not be right of any side.
		if cross(vs[i], vs[(i+1)%len(vs)], d) < 0 {
			return false
		}
	}
	return true
}

// router routes the edges in the layout orientation.
type router struct {
	g   *ranked
	pos []Point // ranked node positions
	// left and right are how far each ranked node reaches from its x.
	left, right []float64
	bandUp      []float64 // by rank: how far the rank's band reaches above its y
	bandDn      []float64 // and below
	ys          []float64
	nodesep     float64
	// ranksep is the separation between ranks as laid out: half of ranksep
	// when the graph has edge labels.
	ranksep float64
	rankDir
	nodes []NodeResult
	// tree holds the clusters, when the graph has them.
	tree *clusterTree
	// labelAlong is, for the ranked nodes that hold an edge label, the
	// label's extent along the rank.
	labelAlong map[int]float64
	// routed holds, for the virtual nodes of the chains already routed,
	// how far their curve reaches across the band of their rank. As
	// section 5.1.1 of Gansner et al. describes, the box of a virtual node
	// shrinks to its curve, so that the edges routed later keep clear of
	// the curve rather than of the node.
	routed map[int]routedBox
	// loopLabels is, by edge, the extent along the rank of the label of a
	// loop.
	loopLabels []float64
	// flatLabels holds the labels of edges within a rank.
	flatLabels map[int]flatLabel
	// sameTail lists, by edge, the edges of its sametail group.
	sameTail map[int][]int
	// ports holds, by edge, where its tail and its head attach when they
	// have ports.
	ports [][2]portEnd
}

// end returns where end j (0 for the tail, 1 for the head) of edge i
// attaches to the ranked node v: the center of its port's box, or the
// center of the node.
func (r *router) end(i, j, v int) Point {
	if pe := r.ports[i][j]; pe.set {
		return add(r.pos[v], pe.off)
	}
	return r.pos[v]
}

// insideEnd returns the test that clips end j of edge i at its node: the
// box of its port, or the node's outline.
func (r *router) insideEnd(i, j, v int) func(Point) bool {
	if pe := r.ports[i][j]; pe.set {
		c := add(r.pos[v], pe.off)
		return func(q Point) bool {
			return math.Abs(q.X-c.X) <= pe.half.X && math.Abs(q.Y-c.Y) <= pe.half.Y
		}
	}
	c := r.pos[v]
	return func(q Point) bool { return r.inside(v, c, q) }
}

// sameTailPoint returns the point of the tail's outline that the edges of
// edge i's sametail group share: in the mean direction from the tail to
// their heads, as documented for sametail.
func (r *router) sameTailPoint(i int, ends [][2]int) (Point, bool) {
	group := r.sameTail[i]
	if len(group) < 2 {
		return Point{}, false
	}
	t := ends[i][0]
	c := r.pos[t]
	var d Point
	for _, j := range group {
		d = add(d, normalize(sub(r.pos[ends[j][1]], c)))
	}
	if d == (Point{}) {
		return Point{}, false
	}
	d = normalize(d)
	// Out along d until the point leaves the outline.
	far := max(r.left[t], r.right[t], r.nodes[r.g.nodes[t].real].W, r.nodes[r.g.nodes[t].real].H) * 2
	seg := [4]Point{c, c, add(c, scale(d, far)), add(c, scale(d, far))}
	in := func(q Point) bool { return r.inside(t, c, q) }
	return cubic(seg, boundary(seg, in, 0, 1)), true
}

// Clip against the outside of the stroke. A record's height already
// includes half a point beyond each horizontal border.
func (r *router) inside(real int, center, p Point) bool {
	n := &r.nodes[real]
	pen := n.layoutWidth()
	if n.Borderless() {
		pen = 0
	}
	h := n.H + pen
	if n.Shape == "record" {
		h--
	}
	return insideOutline(n, r.orient(sub(p, center), 0), n.W+pen, h)
}

// crossesNear reports whether two chains exchange their left-to-right
// order within two ranks. A routed crossing can use the space on both
// sides of the other curve, while a label or a cluster remains an obstacle.
func (r *router) crossesNear(v, u int) bool {
	if _, ok := r.routed[u]; !ok {
		return false
	}
	if _, ok := r.labelAlong[u]; ok || r.clusterOf(v) != r.clusterOf(u) {
		return false
	}
	left := r.g.nodes[u].order < r.g.nodes[v].order
	for _, down := range []bool{false, true} {
		a, b := v, u
		for range 2 {
			a, b = r.g.chainNeighbor(a, down), r.g.chainNeighbor(b, down)
			if a < 0 || b < 0 || a == b {
				break
			}
			if (r.g.nodes[b].order < r.g.nodes[a].order) != left {
				return true
			}
		}
	}
	return false
}

func (g *ranked) chainNeighbor(v int, down bool) int {
	n := &g.nodes[v]
	if n.real < 0 {
		if down && len(n.down) == 1 {
			return g.edges[n.down[0]].lower
		}
		if !down && len(n.up) == 1 {
			return g.edges[n.up[0]].upper
		}
	}
	return -1
}

// between reports whether v is the only intermediate node of a chain
// between these ends.
func (r *router) between(v int, ends [2]int) bool {
	return r.g.chainNeighbor(v, false) == ends[0] && r.g.chainNeighbor(v, true) == ends[1]
}

// convergingBounds gives the right limit of the left chain and the left
// limit of the right one when they alone occupy a rank, meet at the
// next node and carry one label on the left.
func (r *router) convergingBounds(rank []int) (float64, float64, bool) {
	if r.tree != nil || len(rank) != 2 {
		return 0, 0, false
	}
	l, h := rank[0], rank[1]
	width, labeled := r.labelAlong[l]
	if _, other := r.labelAlong[h]; !labeled || other {
		return 0, 0, false
	}
	a, b := r.g.chainNeighbor(l, false), r.g.chainNeighbor(h, false)
	c := r.g.chainNeighbor(l, true)
	if a < 0 || b < 0 || a == b || c < 0 || c != r.g.chainNeighbor(h, true) ||
		r.g.nodes[a].real < 0 || r.g.nodes[b].real < 0 || r.g.nodes[c].real < 0 {
		return 0, 0, false
	}
	// The reference measures both turns from the right chain, half
	// nodesep to its left. The right edge clears two label pads, the
	// left one the label and a quarter of nodesep plus one point.
	sep := math.Round(r.nodesep)
	x := r.pos[h].X - math.Floor(half(sep))
	room := width + math.Floor(sep/4)
	// A short label only needs room up to the side it would reach
	// with the left edge straight across the label band.
	i := r.g.nodes[l].rank
	p, q := r.pos[a], r.pos[c]
	straight := rightmostAt([]Point{p, p, q, q}, r.ys[i]-r.bandDn[i], r.ys[i]+r.bandUp[i], r.pos[l].X)
	return x - room - 1, min(x-2*labelPad, straight+room), true
}

// bounds returns the free horizontal range around a ranked node: from the
// right side of its left neighbor plus half nodesep to the left side of its
// right neighbor minus half nodesep. With clusters, the box of a cluster
// that has the neighbor and not the node bounds the range instead, half a
// margin away, and so does the box of the innermost cluster of the node.
// The vertical range [down, up] of the bound widens to the boxes that bound
// it, unless the edge enters them: ends are the ends of the edge.
func (r *router) bounds(v int, ends [2]int, fitting bool) (lo, hi, down, up float64) {
	rn := r.g.nodes[v]
	rank := r.g.ranks[rn.rank]
	lo, hi = math.Inf(-1), math.Inf(1)
	down, up = math.Inf(1), math.Inf(-1)
	if left, right, ok := r.convergingBounds(rank); ok {
		if v == rank[0] {
			hi = left
		} else {
			lo = right
		}
		return lo, hi, down, up
	}
	box := func(c int) [2]Point {
		b := r.tree.clusters[c].box
		if !r.tree.contains(c, r.g.clust[ends[0]]) && !r.tree.contains(c, r.g.clust[ends[1]]) {
			down, up = min(down, b[0].Y), max(up, b[1].Y)
		}
		return b
	}
	var cv int
	if r.tree != nil {
		cv = r.g.clust[v]
		if cv > 0 {
			b := r.tree.clusters[cv].box
			lo, hi = b[0].X+half(clusterMargin), b[1].X-half(clusterMargin)
		}
	}
	l := rn.order - 1
	for l >= 0 && r.crossesNear(v, rank[l]) {
		l--
	}
	if l >= 0 {
		u := rank[l]
		along, label := r.labelAlong[u]
		if cu := r.clusterOf(u); cu >= 0 && r.tree.common(cv, cu) != cu {
			a := r.tree.childToward(r.tree.common(cv, cu), cu)
			lo = max(lo, box(a)[1].X+half(clusterMargin))
		} else if label && r.between(u, ends) {
			// A parallel chain passes one point beyond the preceding
			// label, measured from its own virtual node.
			lo = max(lo, r.pos[u].X+along+1)
		} else {
			x, _ := r.reach(u, ends, true)
			lo = max(lo, x+r.right[u]+half(r.nodesep))
		}
	}
	h := rn.order + 1
	for h < len(rank) && r.crossesNear(v, rank[h]) {
		h++
	}
	if h < len(rank) {
		u := rank[h]
		if cu := r.clusterOf(u); cu >= 0 && r.tree.common(cv, cu) != cu {
			a := r.tree.childToward(r.tree.common(cv, cu), cu)
			hi = min(hi, box(a)[0].X-half(clusterMargin))
		} else if along, ok := r.labelAlong[v]; ok {
			// Observed on the reference: the label, right of the edge,
			// keeps a quarter of nodesep from the edge of a virtual node
			// that comes next, and half nodesep from the side of a real
			// one.
			switch {
			case r.g.nodes[u].real >= 0:
				hi = min(hi, r.pos[u].X-r.left[u]-half(r.nodesep)-along)
			case r.between(u, ends):
				// Parallel chains have separate label slots. Route on
				// the left side of this slot, with its two label pads.
				hi = min(hi, r.pos[v].X+2*labelPad-math.Floor(r.nodesep/4))
			default:
				x, _ := r.reach(u, ends, false)
				hi = min(hi, x-math.Floor(r.nodesep/4)-along)
			}
		} else {
			x, routed := r.reach(u, ends, false)
			left := r.left[u]
			if _, labeled := r.labelAlong[u]; fitting && routed && labeled {
				// A routed label lies to the right of its curve. The curve
				// itself bounds the free space to its left.
				left = 0
			}
			hi = min(hi, x-left-half(r.nodesep))
		}
	}
	if _, ok := r.labelAlong[v]; ok && labelMode == 1 {
		hi = min(hi, r.pos[v].X)
	}
	return lo, hi, down, up
}

var labelMode = 2

// routedBox is how far a routed curve reaches across the band of the rank
// of one of its virtual nodes, and the ends of its chain.
type routedBox struct {
	lo, hi float64
	ends   [2]int
}

// reach returns where a neighbor u on the rank of a chain between ends
// stands for its gates: its position, or, once u's chain is routed, the
// side of its curve that faces the chain, the right side when u lies left.
// Observed on the reference: the curves of edges between the same nodes
// do not narrow each other's gates.
func (r *router) reach(u int, ends [2]int, fromLeft bool) (x float64, routed bool) {
	b, ok := r.routed[u]
	if !ok || b.ends == ends || b.ends == [2]int{ends[1], ends[0]} {
		return r.pos[u].X, false
	}
	if fromLeft {
		return b.hi, true
	}
	return b.lo, true
}

// markRouted records, for each virtual node of a routed chain, how far its
// curve reaches across the band of its rank.
func (r *router) markRouted(chain []int, pts []Point) {
	if len(chain) <= 2 {
		return
	}
	if r.routed == nil {
		r.routed = map[int]routedBox{}
	}
	segs := segments(pts)
	// How far each segment's control points reach across the ranks, to
	// skip the segments away from a band.
	span := make([][2]float64, len(segs))
	for j, sg := range segs {
		span[j] = [2]float64{min(sg[0].Y, sg[1].Y, sg[2].Y, sg[3].Y), max(sg[0].Y, sg[1].Y, sg[2].Y, sg[3].Y)}
	}
	for _, v := range chain[1 : len(chain)-1] {
		rk := r.g.nodes[v].rank
		y0, y1 := r.ys[rk]-r.bandDn[rk], r.ys[rk]+r.bandUp[rk]
		b := routedBox{lo: math.Inf(1), hi: math.Inf(-1), ends: [2]int{chain[0], chain[len(chain)-1]}}
		for j, sg := range segs {
			if span[j][1] < y0 || span[j][0] > y1 {
				continue
			}
			for k := 0; k <= 64; k++ {
				q := cubic(sg, float64(k)/64)
				if q.Y >= y0 && q.Y <= y1 {
					b.lo, b.hi = min(b.lo, q.X), max(b.hi, q.X)
				}
			}
		}
		if b.lo <= b.hi {
			r.routed[v] = b
		}
	}
}

// clusterOf returns the innermost cluster of a ranked node, or -1 when the
// graph has no clusters.
func (r *router) clusterOf(v int) int {
	if r.tree == nil {
		return -1
	}
	return r.g.clust[v]
}

// gate is a horizontal opening the path crosses, at height y.
type gate struct {
	y, lo, hi float64
}

// chainGates gives the openings at the top and bottom of each intermediate
// rank, the corridor of section 5.
func (r *router) chainGates(chain []int) []gate {
	var gates []gate
	for _, v := range chain[1 : len(chain)-1] {
		lo, hi, down, up := r.bounds(v, [2]int{chain[0], chain[len(chain)-1]}, false)
		rank := r.g.nodes[v].rank
		// A box widens the gates up to the bands of the neighboring ranks.
		up = min(up, r.ys[rank-1]-r.bandDn[rank-1])
		down = max(down, r.ys[rank+1]+r.bandUp[rank+1])
		gates = append(gates,
			gate{y: max(r.ys[rank]+r.bandUp[rank], up), lo: lo, hi: hi},
			gate{y: min(r.ys[rank]-r.bandDn[rank], down), lo: lo, hi: hi})
	}
	return gates
}

// funnel finds the shortest path from src down to dst through horizontal
// gates of decreasing y, by the funnel (string pulling) method.
func funnel(src, dst Point, gates []gate) []Point {
	// Walking down, the left hand points to +x.
	type portal struct{ left, right Point }
	var portals []portal
	for _, g := range gates {
		lo, hi := g.lo, g.hi
		if math.IsInf(lo, -1) {
			lo = min(src.X, dst.X, hi) - 1e6
		}
		if math.IsInf(hi, 1) {
			hi = max(src.X, dst.X, lo) + 1e6
		}
		portals = append(portals, portal{left: Point{hi, g.y}, right: Point{lo, g.y}})
	}
	portals = append(portals, portal{left: dst, right: dst})

	path := []Point{src}
	apex, left, right := src, src, src
	apexIdx, leftIdx, rightIdx := -1, -1, -1
	for i := 0; i < len(portals); i++ {
		pl, pr := portals[i].left, portals[i].right
		// Tighten the right side.
		if cross(apex, right, pr) >= 0 {
			if apex == right || cross(apex, left, pr) < 0 {
				right, rightIdx = pr, i
			} else {
				path = append(path, left)
				apex, apexIdx = left, leftIdx
				left, right = apex, apex
				leftIdx, rightIdx = apexIdx, apexIdx
				i = apexIdx
				continue
			}
		}
		// Tighten the left side.
		if cross(apex, left, pl) <= 0 {
			if apex == left || cross(apex, right, pl) > 0 {
				left, leftIdx = pl, i
			} else {
				path = append(path, right)
				apex, apexIdx = right, rightIdx
				left, right = apex, apex
				leftIdx, rightIdx = apexIdx, apexIdx
				i = apexIdx
				continue
			}
		}
	}
	if path[len(path)-1] != dst {
		path = append(path, dst)
	}
	return path
}

// splineThrough returns a piecewise cubic Bezier curve through the points
// of a path: the tangent at an inner point follows the direction from the
// point before it to the point after it, with a length of a third of each
// segment; at both ends the curve leaves and arrives without a tangent, as
// the reference's curves between node centers do.
func splineThrough(path []Point) []Point {
	n := len(path)
	tangent := make([]Point, n)
	for i := 1; i+1 < n; i++ {
		tangent[i] = normalize(sub(path[i+1], path[i-1]))
	}
	out := []Point{path[0]}
	for i := 0; i+1 < n; i++ {
		l := dist(path[i], path[i+1]) / 3
		out = append(out,
			add(path[i], scale(tangent[i], l)),
			sub(path[i+1], scale(tangent[i+1], l)),
			path[i+1])
	}
	return out
}

// curveMiddle returns the point halfway along a piecewise curve.
func curveMiddle(segs [][4]Point) Point {
	const steps = 32
	var pts []Point
	for _, sg := range segs {
		for k := 0; k <= steps; k++ {
			pts = append(pts, cubic(sg, float64(k)/steps))
		}
	}
	var total float64
	for i := 1; i < len(pts); i++ {
		total += dist(pts[i-1], pts[i])
	}
	var run float64
	for i := 1; i < len(pts); i++ {
		d := dist(pts[i-1], pts[i])
		if run+d >= half(total) && d > 0 {
			return lerp(pts[i-1], pts[i], (half(total)-run)/d)
		}
		run += d
	}
	return pts[0]
}

// segments splits a piecewise curve into its cubic segments.
func segments(pts []Point) [][4]Point {
	var segs [][4]Point
	for i := 0; i+3 < len(pts); i += 3 {
		segs = append(segs, [4]Point{pts[i], pts[i+1], pts[i+2], pts[i+3]})
	}
	return segs
}

func join(segs [][4]Point) []Point {
	if len(segs) == 0 {
		return nil
	}
	out := []Point{segs[0][0]}
	for _, s := range segs {
		out = append(out, s[1], s[2], s[3])
	}
	return out
}

// boundary finds, by bisection, where a segment crosses from inside (at t0)
// to outside (at t1) of a node, or the reverse.
func boundary(seg [4]Point, in func(Point) bool, t0, t1 float64) float64 {
	for range 50 {
		m := (t0 + t1) / 2
		if in(cubic(seg, m)) == in(cubic(seg, t0)) {
			t0 = m
		} else {
			t1 = m
		}
	}
	return (t0 + t1) / 2
}

// The reference clips nodes and arrows at the last inside sample once
// successive samples differ by at most half a point on each axis.
func clipParameter(seg [4]Point, in func(Point) bool, inside, outside float64) float64 {
	start := inside
	prev := cubic(seg, inside)
	for range 50 {
		m := (inside + outside) / 2
		p := cubic(seg, m)
		if in(p) {
			inside = m
		} else {
			outside = m
		}
		if math.Abs(p.X-prev.X) <= 0.5 && math.Abs(p.Y-prev.Y) <= 0.5 {
			// A tiny node in a taller rank can lie entirely behind
			// the curve. Use the closest sample in that case.
			if inside == start && !in(cubic(seg, start)) {
				return m
			}
			break
		}
		prev = p
	}
	return inside
}

// clipStart removes the part of a curve that lies inside the node it starts
// in.
func clipStart(segs [][4]Point, in func(Point) bool) [][4]Point {
	if in == nil {
		return segs
	}
	for i, s := range segs {
		if !in(s[3]) {
			t := clipParameter(s, in, 0, 1)
			_, segs[i] = splitCubic(s, t)
			return segs[i:]
		}
	}
	return segs
}

// clipEnd removes the part of a curve that lies inside the node it ends in.
func clipEnd(segs [][4]Point, in func(Point) bool) [][4]Point {
	if in == nil {
		return segs
	}
	for i := len(segs) - 1; i >= 0; i-- {
		s := segs[i]
		if !in(s[0]) {
			t := clipParameter(s, in, 1, 0)
			segs[i], _ = splitCubic(s, t)
			return segs[:i+1]
		}
	}
	return segs
}

// reverseCurve reverses the direction of a piecewise curve.
func reverseCurve(pts []Point) []Point {
	out := slices.Clone(pts)
	slices.Reverse(out)
	return out
}

// arrowAtEnd trims the curve within the reach of the arrow. The polygon
// keeps its full length even when the remaining curve is shorter.
func arrowAtEnd(segs [][4]Point, shape string, size float64, style *DrawingStyle) ([][4]Point, Arrow) {
	penWidth := style.layoutWidth()
	a := Arrow{Shape: shape, Size: size, PenWidth: penWidth, bold: style.PenWidth != penWidth}
	end := segs[len(segs)-1][3]
	if size == 0 {
		a.Tip, a.Base = end, end
		return segs, a
	}
	length := float64(arrowLength * size)
	miter := arrowMiter
	if penWidth != 1 {
		// The stroked tip of a wider pen reaches further: the miter of half
		// the pen over the sine of the half angle of the arrowhead, which
		// widens above 4 points.
		hw := float64(arrowHalfWidth * max(1, penWidth/4))
		miter = float64(half(penWidth)*hypot(arrowLength, hw)) / hw
	}
	reach := length + miter
	in := func(p Point) bool { return dist(p, end) <= reach }
	i := len(segs) - 1
	for i > 0 && in(segs[i][0]) {
		i--
	}
	t := clipParameter(segs[i], in, 1, 0)
	segs[i], _ = splitCubic(segs[i], t)
	dir := normalize(sub(end, segs[i][3]))
	a.Tip = sub(end, scale(dir, miter))
	a.Base = sub(a.Tip, scale(dir, length))
	return segs[:i+1], a
}

// ArrowPolygon returns the outline of an arrowhead: the two corners of its
// base and its tip.
func ArrowPolygon(a Arrow) []Point {
	dir := normalize(sub(a.Tip, a.Base))
	if a.bold {
		// Bold adds a second point of stroke at drawing time. Keep the
		// miter at the node boundary without moving the curve's end.
		offset := scale(dir, arrowMiter)
		a.Tip, a.Base = sub(a.Tip, offset), sub(a.Base, offset)
	}
	perp := Point{-dir.Y, dir.X}
	hw := arrowHalfWidth * a.Size
	if a.PenWidth > 4 {
		// The arrowhead of a pen wider than 4 points widens with it.
		hw = float64(hw * a.PenWidth / 4)
	}
	return []Point{add(a.Base, scale(perp, hw)), a.Tip, sub(a.Base, scale(perp, hw))}
}

// edgeAttrs are the attributes that decide how an edge is drawn.
type edgeAttrs struct {
	DrawingStyle
	head, tail string // arrowhead shapes, "" for none
	size       float64
}

func readEdgeAttrs(g *graph.Graph, e *graph.Edge) edgeAttrs {
	a := edgeAttrs{
		DrawingStyle: drawingStyle(graph.EdgeKind, func(name string) graph.Value { return edgeValue(g, e, name) }),
		size:         number(edgeValue(g, e, "arrowsize"), 1, 0),
	}
	defDir := "forward"
	if !g.Directed() {
		defDir = "none"
	}
	dir := supported(graph.EdgeKind, "dir", edgeValue(g, e, "dir"), defDir)
	if !g.Directed() && !isSet(edgeValue(g, e, "dir")) {
		dir = "none"
	}
	head := supported(graph.EdgeKind, "arrowhead", edgeValue(g, e, "arrowhead"), "normal")
	tail := supported(graph.EdgeKind, "arrowtail", edgeValue(g, e, "arrowtail"), "normal")
	if (dir == "forward" || dir == "both") && head != "none" {
		a.head = head
	}
	if (dir == "back" || dir == "both") && tail != "none" {
		a.tail = tail
	}
	return a
}

// routeEdges routes every edge of the graph, in edge order, in the layout
// orientation.
func (r *router) routeEdges(g *graph.Graph, ends [][2]int, chains [][]int, polyline bool) []EdgeResult {
	edges := g.Edges()
	out := make([]EdgeResult, len(edges))
	// Parallel edges: their index among the edges between the same nodes.
	type pairKey struct{ a, b int }
	groups := map[pairKey][]int{}
	keyOf := func(i int) pairKey {
		if chain := chains[i]; len(chain) > 2 {
			// A labeled edge or an edge with ports has its own chain.
			// Only curves sharing the same chain need a lateral offset.
			return pairKey{chain[0], chain[1]}
		}
		t, h := ends[i][0], ends[i][1]
		if t > h {
			t, h = h, t
		}
		return pairKey{t, h}
	}
	for i := range edges {
		k := keyOf(i)
		groups[k] = append(groups[k], i)
	}
	// Among parallel edges, those that go down the ranks come first, then
	// the reversed ones, each in edge order.
	reversed := func(i int) bool {
		return r.g.nodes[ends[i][0]].rank > r.g.nodes[ends[i][1]].rank
	}
	for _, group := range groups {
		slices.SortStableFunc(group, func(a, b int) int {
			ra, rb := reversed(a), reversed(b)
			switch {
			case ra == rb:
				return 0
			case !ra:
				return -1
			}
			return 1
		})
	}
	// As section 5.1.1 suggests, the shorter edges are routed first; and,
	// as observed on the reference, of two edges as long, the one further
	// right. An edge routed narrows the gates of those routed after it.
	order := make([]int, len(edges))
	for i := range order {
		order[i] = i
	}
	length := func(i int) int {
		if len(chains[i]) > 2 {
			return len(chains[i])
		}
		return 0
	}
	right := func(i int) float64 {
		if len(chains[i]) > 2 {
			return r.pos[chains[i][1]].X
		}
		return math.Inf(-1)
	}
	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Or(cmp.Compare(length(a), length(b)), cmp.Compare(right(b), right(a)))
	})
	for _, i := range order {
		e := edges[i]
		a := readEdgeAttrs(g, e)
		res := EdgeResult{Edge: e, DrawingStyle: a.DrawingStyle}
		group := groups[keyOf(i)]
		idx := slices.Index(group, i)
		off := float64(idx) - half(float64(len(group)-1))
		t, h := ends[i][0], ends[i][1]
		clip := [2]func(Point) bool{r.insideEnd(i, 0, t), r.insideEnd(i, 1, h)}
		back := reversed(i)
		var pts []Point
		switch {
		case t == h:
			// Nested loops reach past the loops inside them: nodesep
			// beyond an unlabeled one, past the label of a labeled one.
			var inner float64
			for _, j := range group[:idx] {
				if r.loopLabels[j] > 0 {
					inner += r.loopLabels[j]
				} else {
					inner += r.nodesep
				}
			}
			pts = r.loop(t, inner)
		case chains[i] == nil:
			neighbors := r.g.flatNeighbors(t, h)
			label, labeled := r.flatLabels[i]
			ports := r.ports[i]
			fromPorts := neighbors && len(group) == 1 && hasPort(ports)
			// An interior cell can attach in any direction. A boundary
			// cell keeps its attachment on an exposed side.
			freeEnds := (!ports[0].set || ports[0].interior()) && (!ports[1].set || ports[1].interior())
			switch {
			case r.g.raised[i] != 0:
				pts = r.raisedFlat(t, h, r.g.raised[i], label.across, polyline)
			case fromPorts && labeled && freeEnds:
				var pos Point
				pts, pos = r.labeledFlatFromPorts(i, t, h, label, polyline)
				label.portPos = &pos
				r.flatLabels[i] = label
			case fromPorts:
				pts = r.flatFromPorts(i, t, h)
			case labeled:
				pts = r.labeledFlat(t, h, label.index, label.across)
			case neighbors:
				pts = r.flat(t, h, off)
			default:
				pts = r.flatArc(t, h, r.end(i, 0, t), r.end(i, 1, h), idx+1, len(group))
			}
			// From port to port: the ends move with their control points.
			if n := len(pts); n == 4 && !fromPorts {
				dt, dh := sub(r.end(i, 0, t), r.pos[t]), sub(r.end(i, 1, h), r.pos[h])
				pts[0], pts[1] = add(pts[0], dt), add(pts[1], dt)
				pts[2], pts[3] = add(pts[2], dh), add(pts[3], dh)
			}
			back = r.pos[t].X > r.pos[h].X
			if back {
				slices.Reverse(pts)
			}
		default:
			// Attach at the middle of an exposed side of each cell.
			tj, bj, tv, bv := 0, 1, t, h
			if back {
				tj, bj, tv, bv = 1, 0, h, t
			}
			top, bottom := r.end(i, tj, tv), r.end(i, bj, bv)
			dt := r.ports[i][tj].exit(true, r.horizontal, bottom.X-top.X)
			db := r.ports[i][bj].exit(false, r.horizontal, top.X-bottom.X)
			// Start one point towards the opposite rank. At an exposed
			// cell the extra point can only reach the edge of the rank.
			if dt == (Point{}) {
				top.Y -= min(1, r.bandDn[r.g.nodes[tv].rank])
			} else {
				top = add(top, dt)
				top.Y = max(top.Y, r.pos[tv].Y-r.bandDn[r.g.nodes[tv].rank])
				clip[tj] = nil
			}
			if db == (Point{}) {
				bottom.Y += min(1, r.bandUp[r.g.nodes[bv].rank])
			} else {
				bottom = add(bottom, db)
				bottom.Y = min(bottom.Y, r.pos[bv].Y+r.bandUp[r.g.nodes[bv].rank])
				clip[bj] = nil
			}
			pts = r.chain(chains[i], top, bottom, float64(off*r.nodesep), polyline)
			if n := len(pts); n >= 4 {
				aimAtPort(pts, 0, 1, 3, dt)
				aimAtPort(pts, n-1, n-2, n-4, db)
			}
			r.markRouted(chains[i], pts)
		}
		if p, ok := r.sameTailPoint(i, ends); ok && t != h && len(pts) > 1 && !r.ports[i][0].set {
			// The curve leaves from the shared point, its first control
			// point moved with it.
			at, next := 0, 1
			if back {
				at, next = len(pts)-1, len(pts)-2
			}
			pts[next] = add(pts[next], sub(p, pts[at]))
			pts[at] = p
			clip[0] = nil
		}
		segs := segments(pts)
		// The second cut samples what remains of the first. Clip in
		// rank order, or left to right along a rank, even for a back edge.
		if back {
			clip[0], clip[1] = clip[1], clip[0]
			a.tail, a.head = a.head, a.tail
		}
		segs = clipStart(segs, clip[0])
		segs = clipEnd(segs, clip[1])
		if len(segs) > 0 {
			// Where the edge meets its nodes, before the arrowheads, and
			// its middle, for the external labels.
			res.TailEnd, res.HeadEnd = segs[0][0], segs[len(segs)-1][3]
			res.middle = curveMiddle(segs)
		}
		if a.tail != "" && len(segs) > 0 {
			rev := segments(reverseCurve(join(segs)))
			rev, res.Tail = arrowAtEnd(rev, a.tail, a.size, &a.DrawingStyle)
			segs = segments(reverseCurve(join(rev)))
		}
		if a.head != "" && len(segs) > 0 {
			segs, res.Head = arrowAtEnd(segs, a.head, a.size, &a.DrawingStyle)
		}
		res.Points = join(segs)
		if back {
			slices.Reverse(res.Points)
			res.Tail, res.Head = res.Head, res.Tail
			res.TailEnd, res.HeadEnd = res.HeadEnd, res.TailEnd
		}
		out[i] = res
	}
	return out
}

// aimAtPort makes the curve meet the cell at a right angle, with the
// same reach as a flat edge between ports.
func aimAtPort(pts []Point, at, next, other int, exit Point) {
	if exit != (Point{}) {
		d := dist(pts[at], pts[other])
		pts[next] = add(pts[at], scale(normalize(exit), float64(d*4)/9))
	}
}

// chain returns the curve of an edge through its chain of ranked nodes, from
// top, where it attaches to the upper node, to bottom, where it attaches to
// the lower one, moved sideways by off for parallel edges.
func (r *router) chain(chain []int, top, bottom Point, off float64, polyline bool) []Point {
	if len(chain) == 2 {
		if polyline {
			return []Point{top, top, bottom, bottom}
		}
		return []Point{top, add(top, Point{off, 0}), add(bottom, Point{off, 0}), bottom}
	}
	gates := r.chainGates(chain)
	if !polyline && off == 0 && len(chain) >= 6 {
		if pts := r.verticalRun(chain, top, bottom, gates); pts != nil {
			return pts
		}
	}
	path := funnel(top, bottom, gates)
	if len(path) == 2 && !polyline {
		// Nothing in the way: one curve, as between neighboring ranks.
		return []Point{top, add(top, Point{off, 0}), add(bottom, Point{off, 0}), bottom}
	}
	for j := 1; j+1 < len(path); j++ {
		path[j].X += off
	}
	if polyline {
		var pts []Point
		for j := 0; j+1 < len(path); j++ {
			if j == 0 {
				pts = append(pts, path[0])
			}
			pts = append(pts, lerp(path[j], path[j+1], 1.0/3), lerp(path[j], path[j+1], 2.0/3), path[j+1])
		}
		return pts
	}
	if off == 0 && len(path) > 2 {
		if pts := r.oneBendSpline(path, chain, gates); pts != nil {
			return pts
		}
	}
	return splineThrough(path)
}

// verticalRun keeps a long run of aligned virtual nodes straight, as in
// section 5.1.1 of Gansner et al. With at least four such nodes the reference
// joins the vertical segment a point beyond the centers of the second and
// penultimate virtual nodes. Each end curve has a vertical tangent there.
func (r *router) verticalRun(chain []int, top, bottom Point, gates []gate) []Point {
	x := r.pos[chain[1]].X
	for _, v := range chain[1 : len(chain)-1] {
		if _, label := r.labelAlong[v]; label || r.pos[v].X != x {
			return nil
		}
	}
	a := Point{x, r.pos[chain[2]].Y + 1}
	b := Point{x, r.pos[chain[len(chain)-3]].Y - 1}
	first := [4]Point{top, top, {x, a.Y + float64(dist(top, a)*4)/9}, a}
	last := [4]Point{b, {x, b.Y - float64(dist(b, bottom)*4)/9}, bottom, bottom}
	if first[2].Y > top.Y || last[1].Y < bottom.Y {
		return nil
	}
	for j := 0; j < len(gates); j += 2 {
		g, low := gates[j], gates[j+1].y
		if x < g.lo || x > g.hi || !withinBand(first, low, g.y, g.lo, g.hi) || !withinBand(last, low, g.y, g.lo, g.hi) {
			return nil
		}
	}
	return []Point{top, top, first[2], a, a, a, b, last[1], bottom, bottom}
}

// oneBendSpline fits a pair of cubics on the open side of the ranks around
// the corner farthest from the chord. The tangent bisects the original
// path at that corner even when the curve can skip the next one.
func (r *router) oneBendSpline(path []Point, chain []int, gates []gate) []Point {
	a, b := path[0], path[len(path)-1]
	k := 1
	for i := 2; i < len(path)-1; i++ {
		if math.Abs(cross(a, b, path[i])) > math.Abs(cross(a, b, path[k])) {
			k = i
		}
	}
	p := path[k]
	// The turn must be around a node or a label between parallel edges,
	// on the same open side of every rank.
	toLeft := cross(a, b, p) < 0
	aroundObstacle := false
	ends := [2]int{chain[0], chain[len(chain)-1]}
	_, labeled := r.labelAlong[chain[len(chain)/2]]
	for i, v := range chain[1 : len(chain)-1] {
		g, bottom := gates[2*i], gates[2*i+1]
		rank := r.g.ranks[r.g.nodes[v].rank]
		open, wall, neighbor := math.IsInf(g.hi, 1), g.lo, len(rank)-2
		if toLeft {
			open, wall, neighbor = math.IsInf(g.lo, -1), g.hi, 1
		}
		if !open {
			return nil
		}
		if len(rank) < 2 || p.X != wall || (p.Y != g.y && p.Y != bottom.y) {
			continue
		}
		u := rank[neighbor]
		_, neighborLabel := r.labelAlong[u]
		if r.g.nodes[u].real >= 0 || ((labeled || neighborLabel) && r.between(u, ends)) {
			aroundObstacle = true
		}
	}
	if !aroundObstacle {
		return nil
	}
	left, right := bendAt(a, p, b, pathBisector(path, k))
	for i, v := range chain[1 : len(chain)-1] {
		top, bottom := gates[2*i].y, gates[2*i+1].y
		lo, hi, _, _ := r.bounds(v, ends, true)
		if !withinBand(left, bottom, top, lo, hi) || !withinBand(right, bottom, top, lo, hi) {
			return nil
		}
	}
	return []Point{a, a, left[2], p, right[1], b, b}
}

// bendAt fits two cubics meeting at p with the given tangent.
func bendAt(a, p, b, tangent Point) (left, right [4]Point) {
	return [4]Point{a, a, sub(p, scale(tangent, float64(dist(a, p)*4)/9)), p},
		[4]Point{p, add(p, scale(tangent, float64(dist(p, b)*4)/9)), b, b}
}

// withinBand checks the part of a descending cubic inside a rank's band.
func withinBand(c [4]Point, bottom, top, lo, hi float64) bool {
	if min(c[0].Y, c[1].Y, c[2].Y, c[3].Y) >= top || max(c[0].Y, c[1].Y, c[2].Y, c[3].Y) <= bottom {
		return true
	}
	if c[0].Y < c[1].Y || c[1].Y < c[2].Y || c[2].Y < c[3].Y {
		return false
	}
	if c[0].Y > top {
		_, c = splitCubic(c, boundary(c, func(p Point) bool { return p.Y > top }, 0, 1))
	}
	if c[3].Y < bottom {
		c, _ = splitCubic(c, boundary(c, func(p Point) bool { return p.Y < bottom }, 0, 1))
	}
	minP, maxP := cubicExtent(c)
	const epsilon = 1e-8 // rounding at a corner on the wall
	return minP.X >= lo-epsilon && maxP.X <= hi+epsilon
}

// A raised label between two neighbors does not interrupt their flat edge.
func (g *ranked) flatNeighbors(t, h int) bool {
	a, b := &g.nodes[t], &g.nodes[h]
	if a.order > b.order {
		a, b = b, a
	}
	for i := a.order + 1; i < b.order; i++ {
		if !g.nodes[g.ranks[a.rank][i]].flatLabel() {
			return false
		}
	}
	return true
}

// raisedFlat rounds the corner below the label and the top left corner
// of the cluster at the other end. Shorten the middle cubic's tangents
// to keep its crest within the band of the label and the cluster.
func (r *router) raisedFlat(t, h, v int, height float64, polyline bool) []Point {
	l, u := t, h
	if r.pos[l].X > r.pos[u].X {
		l, u = u, l
	}
	p := r.pos[v]
	box := r.tree.clusters[r.g.clust[u]].box
	a, b := Point{p.X - r.left[v], p.Y - half(height)}, Point{box[0].X, box[1].Y}
	if polyline {
		// Straight segments follow both corners of the label.
		path := []Point{r.pos[l], a, {p.X + r.right[v], a.Y}, b, r.pos[u]}
		if l != t {
			slices.Reverse(path)
		}
		return flatPolyline(path)
	}
	pts := bisectorSpline([]Point{r.pos[l], a, b, r.pos[u]})
	top := max(p.Y+half(height), b.Y)
	for range 10 {
		if _, hi := cubicExtent([4]Point(pts[3:7])); hi.Y <= top {
			break
		}
		pts[4], pts[5] = lerp(a, pts[4], 0.5), lerp(b, pts[5], 0.5)
	}
	if l != t {
		return reverseCurve(pts)
	}
	return pts
}

// flat returns the curve of an edge between two neighbors of the same rank:
// a straight curve, moved off the others between them by off times
// nodesep.
func (r *router) flat(t, h int, off float64) []Point {
	a, b := r.pos[t], r.pos[h]
	if off == 0 {
		return []Point{a, lerp(a, b, 1.0/3), lerp(a, b, 2.0/3), b}
	}
	d := Point{0, float64(off * r.nodesep)}
	return []Point{a, add(a, d), add(b, d), b}
}

// flatLabel describes the space reserved for a flat edge label. A port
// route places its label on the fitted curve.
type flatLabel struct {
	index            int
	x, along, across float64
	portPos          *Point
}

// labeledFlatFromPorts routes between the port centers, leaving the
// clipping to routeEdges. In the reference the curve clears a horizontal
// span the width of the label. Its height depends on nodesep and on which
// side of the rank the ports lie. In LR the same construction runs down
// the page, and the label sits to the right of its curve.
func (r *router) labeledFlatFromPorts(i, t, h int, label flatLabel, polyline bool) ([]Point, Point) {
	a, b := r.end(i, 0, t), r.end(i, 1, h)
	rank := r.pos[t].Y
	axis := 1.0
	if r.horizontal {
		axis = -1
	}
	a.Y, b.Y = (a.Y-rank)*axis, (b.Y-rank)*axis
	backward := a.X > b.X
	if backward {
		a, b = b, a
	}
	gap := math.Floor(half(math.Round(r.nodesep)))
	y, side := gap+2, 1.0
	if a.Y < 0 || b.Y < 0 || (r.horizontal && a.Y == 0 && b.Y == 0) {
		// Below the rank the whole label lies inside the bend.
		// The additional clearance grows with its height up to a
		// quarter of nodesep plus one point.
		y = -(gap + min(label.across-4, math.Floor(half(gap))+1) + label.across)
		side = -1
	}
	lo, hi := label.x-half(label.along), label.x+half(label.along)
	path := []Point{a}
	for _, q := range []Point{{lo, y}, {hi, y}, b} {
		// Keep just the corners that obstruct the straight route.
		for len(path) >= 2 && side*cross(path[len(path)-2], path[len(path)-1], q) >= 0 {
			path = path[:len(path)-1]
		}
		path = append(path, q)
	}
	pts := flatLabelSpline(path, side, polyline)
	bottom := highestAt(pts, lo, hi, y)
	pos := Point{label.x, rank + float64(axis*(bottom+half(label.across)))}
	for j := range pts {
		pts[j].Y = rank + float64(axis*pts[j].Y)
	}
	if backward {
		slices.Reverse(pts)
	}
	return pts, pos
}

func flatPolyline(path []Point) []Point {
	pts := []Point{path[0]}
	for i := 1; i < len(path); i++ {
		pts = append(pts, path[i-1], path[i], path[i])
	}
	return pts
}

// flatLabelSpline tries a single bend at the corner farthest from the
// chord. Its tangent still bisects the original path. Keep both bends
// when the resulting cubic cuts across the other corner of the label.
func flatLabelSpline(path []Point, side float64, polyline bool) []Point {
	if polyline {
		return flatPolyline(path)
	}
	if len(path) == 4 {
		a, b := path[0], path[3]
		k := 2
		if side*cross(a, b, path[1]) > side*cross(a, b, path[2]) {
			k = 1
		}
		left, right := bendAt(a, path[k], b, pathBisector(path, k))
		other, seg := path[1], left
		if k == 1 {
			other, seg = path[2], right
		}
		t := boundary(seg, func(p Point) bool { return p.X < other.X }, 0, 1)
		if side*(cubic(seg, t).Y-other.Y) >= 0 {
			return []Point{a, a, left[2], path[k], right[1], b, b}
		}
	}
	return bisectorSpline(path)
}

// flatFromPorts returns the curve of the only edge between two neighbors of
// the same rank when it has a port at an end, as observed on the reference:
// an end at a port leaves the port's box from the middle of the side that
// faces the other end, level, its control point 4/9 of the way along; an
// end without a port gets its control point a sixth of the way towards the
// other end.
func (r *router) flatFromPorts(i, t, h int) []Point {
	nodes := [2]int{t, h}
	ends := [2]Point{r.end(i, 0, t), r.end(i, 1, h)}
	// toward is 1 when the other end lies to the right of end j, else -1.
	toward := func(j int) float64 {
		if r.pos[nodes[1-j]].X < r.pos[nodes[j]].X {
			return -1
		}
		return 1
	}
	for j := range 2 {
		if pe := r.ports[i][j]; pe.set {
			ends[j].X += float64(toward(j) * pe.half.X)
		}
	}
	d := dist(ends[0], ends[1])
	var ctrl [2]Point
	for j := range 2 {
		if r.ports[i][j].set {
			ctrl[j] = Point{ends[j].X + float64(float64(toward(j)*d*4)/9), ends[j].Y}
		} else {
			ctrl[j] = add(ends[j], scale(normalize(sub(ends[1-j], ends[j])), float64(d/6)))
		}
	}
	return []Point{ends[0], ctrl[0], ctrl[1], ends[1]}
}

// flatArc returns the curve of the k-th of n edges between two nodes of the
// same rank that are not neighbors, from start to end, as observed on the
// reference: it goes over the nodes between them through two points, k
// times ranksep/(n+1) above the top of the rank, and nodesep/2 less k times
// nodesep/(n+1) beyond the outer sides of the first and the last node
// between them.
func (r *router) flatArc(t, h int, start, end Point, k, n int) []Point {
	rank := r.g.nodes[t].rank
	lo, hi := r.g.nodes[t].order, r.g.nodes[h].order
	if lo > hi {
		lo, hi = hi, lo
	}
	nodes := r.g.ranks[rank]
	first, last := nodes[lo+1], nodes[hi-1]
	y := r.ys[rank] + r.bandUp[rank] + float64(float64(k)*r.ranksep)/float64(n+1)
	in := half(r.nodesep) - float64(float64(k)*r.nodesep)/float64(n+1)
	left := Point{r.pos[first].X - r.left[first] - in, y}
	right := Point{r.pos[last].X + r.right[last] + in, y}
	if r.g.nodes[t].order > r.g.nodes[h].order {
		left, right = right, left
	}
	return bisectorSpline([]Point{start, left, right, end})
}

// pathBisector is the unit tangent halfway between two path segments.
func pathBisector(path []Point, i int) Point {
	return normalize(add(normalize(sub(path[i], path[i-1])), normalize(sub(path[i+1], path[i]))))
}

// bisectorSpline returns a piecewise cubic Bezier curve through the points
// of a path, as the reference fits the path of a flat edge: the tangent at
// an inner point bisects the angle that the path turns there (Dobkin et
// al., spline fitting), there is none at the ends, and each control point
// lies at 4/9 of its segment along its tangent.
func bisectorSpline(path []Point) []Point {
	n := len(path)
	tangent := make([]Point, n)
	for i := 1; i+1 < n; i++ {
		tangent[i] = pathBisector(path, i)
	}
	out := []Point{path[0]}
	for i := 0; i+1 < n; i++ {
		l := float64(dist(path[i], path[i+1])*4) / 9
		out = append(out,
			add(path[i], scale(tangent[i], l)),
			sub(path[i+1], scale(tangent[i+1], l)),
			path[i+1])
	}
	return out
}

// labeledFlat returns the curve of the k-th labeled flat edge between two
// neighbors, whose labels are across high: as observed on the reference,
// the first is straight, and the next ones bend away from it, alternately
// below and above, a label's height plus 4.3 points further at each level.
func (r *router) labeledFlat(t, h, k int, across float64) []Point {
	a, b := r.pos[t], r.pos[h]
	if k == 0 {
		return []Point{a, a, b, b}
	}
	sign, level := flatLevel(k)
	// A cubic reaches three quarters of the displacement of its control
	// points.
	d := Point{0, float64(sign*float64(level)*(across+4.3)) / 0.75}
	return []Point{a, add(a, d), add(b, d), b}
}

// flatLevel returns the side (1 above, -1 below) and the level of the k-th
// labeled flat edge between two neighbors.
func flatLevel(k int) (sign float64, level int) {
	sign = 1
	if k%2 == 1 {
		sign = -1
	}
	return sign, (k + 1) / 2
}

// loop returns a loop from a node to itself beyond its right side in the
// layout orientation: right of the node in TB and BT, above it in LR
// and RL. It leaves a third of the node's half height off the center,
// reaches nodesep beyond the node, and comes back on the other side.
// A loop around others reaches inner further.
func (r *router) loop(v int, inner float64) []Point {
	n := &r.nodes[r.g.nodes[v].real]
	hw, hh := half(n.W), half(n.H)
	if r.horizontal {
		hw, hh = hh, hw
	}
	dy := hh / 3
	reach := hw + r.nodesep + inner
	local := []Point{
		{0, dy}, {hw + half(r.nodesep), dy}, {reach, float64(dy * 0.75)}, {reach, 0},
		{reach, float64(-dy * 0.75)}, {hw + half(r.nodesep), -dy}, {0, -dy},
	}
	c := r.pos[v]
	out := make([]Point, len(local))
	for i, q := range local {
		out[i] = add(c, q)
	}
	return out
}
