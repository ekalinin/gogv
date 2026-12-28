// SPDX-License-Identifier: MIT
// Provenance: paper Gansner, Koutsofios, North, Vo 1993, A Technique for Drawing Directed Graphs
// Provenance: observed dot 16.1.0

package layout

import (
	"context"
	"math"
	"strconv"

	"github.com/ekalinin/gogv/internal/graph"
	"github.com/ekalinin/gogv/internal/label"
)

// Point is a point in points, y growing upward.
type Point struct{ X, Y float64 }

// NodeResult is a laid-out node.
type NodeResult struct {
	Node  *graph.Node
	X, Y  float64 // center
	W, H  float64
	Shape string
	Label Text
	// LabelText is the label after the escapes that name objects are
	// replaced, before it is split into lines. Records keep the source text.
	LabelText string
	// Fields holds the leaves of a record in label order.
	Fields []RecordField
	DrawingStyle
	// XLabel is the node's external label, centered on XLabelPos; it has
	// no lines and no table when the node has none.
	XLabel    Text
	XLabelPos Point
}

// EdgeResult is a laid-out edge.
type EdgeResult struct {
	Edge *graph.Edge
	// Points are the control points of the edge's cubic Bezier curve: the
	// start point, then three points per segment.
	Points []Point
	DrawingStyle
	// Head and Tail are the arrowheads at the ends: Shape is "" when the
	// end has none. Tip and Base locate the arrow independently of the
	// sampled end of the visible curve.
	Head, Tail Arrow
	// Label is the edge's label, centered on LabelPos; it has no lines
	// and no table when the edge has none. LabelText is its text after the
	// escapes that name objects are replaced.
	Label     Text
	LabelPos  Point
	LabelText string
	// XLabel, HeadLabel and TailLabel are the external labels, centered
	// on their positions; they have no lines and no table when the edge
	// has none.
	XLabel, HeadLabel, TailLabel          Text
	XLabelPos, HeadLabelPos, TailLabelPos Point
	// TailEnd and HeadEnd are the attachments before trimming for arrows.
	TailEnd, HeadEnd Point
	middle           Point // halfway along the untrimmed curve
}

// Arrow is an arrowhead.
type Arrow struct {
	Shape string
	Size  float64
	// PenWidth is the width of the pen of the edge.
	PenWidth  float64
	Base, Tip Point
	bold      bool // draw a wider stroke without shortening the curve
}

// Result is a laid-out graph.
type Result struct {
	Graph *graph.Graph
	// Width and Height are the size of the drawing, in points; it spans
	// from (0, 0) to (Width, Height).
	Width, Height float64
	Nodes         []NodeResult
	Edges         []EdgeResult
	// Label is the graph label, centered on LabelPos; Label.Lines is empty
	// when there is none.
	Label    Text
	LabelPos Point
	// Clusters are the drawn clusters, outer clusters before the clusters
	// nested in them.
	Clusters []ClusterResult
}

// ClusterResult is a laid-out cluster: its box from (X0, Y0) to (X1, Y1),
// and its label, centered on LabelPos.
type ClusterResult struct {
	Graph          *graph.Graph
	X0, Y0, X1, Y1 float64
	DrawingStyle
	Label    Text
	LabelPos Point
}

// Observed on the reference: in a graph with edge labels, how far a label
// node reaches beyond the edge and the label, and the width of the other
// virtual nodes on the ranks of labels; and the room loops keep.
const (
	labelPad         = 2.5
	labelRankVirtual = 7
	// loopGap is the room that loops keep beyond their reach, whatever the
	// size of the node and nodesep.
	loopGap = 18
	// flatLabelLift is how far the label of a flat edge is above it.
	flatLabelLift = 3
	// flatPortAbove and flatPortBelow place the label of a flat edge with
	// a port, as observed on the reference: its bottom flatPortAbove above
	// the center of the rank, or its top flatPortBelow below it.
	flatPortAbove = 11.6
	flatPortBelow = 14
)

// rankDir separates the rank axis from the order along it. The layout
// always starts at the top, with y growing upward.
type rankDir struct {
	horizontal bool // LR or RL
	reverse    bool // BT or RL
}

// orient maps a point in the layout box to the drawing. For an offset
// from a center, the height is zero.
func (d rankDir) orient(q Point, height float64) Point {
	// BT reflects y. LR turns decreasing y into increasing x.
	if d.horizontal != d.reverse {
		q.Y = height - q.Y
	}
	if d.horizontal {
		return Point{q.Y, q.X}
	}
	return q
}

// params are the graph attributes the layout reads.
type params struct {
	rankDir
	nodesep, ranksep float64
	polyline         bool
	search           int
}

func readParams(g *graph.Graph) params {
	dir := supported(graph.GraphKind, "rankdir", graphValue(g, "rankdir"), "TB")
	return params{
		rankDir:  rankDir{horizontal: dir == "LR" || dir == "RL", reverse: dir == "BT" || dir == "RL"},
		nodesep:  number(graphValue(g, "nodesep"), 0.25, 0.02) * pointsPerInch,
		ranksep:  number(graphValue(g, "ranksep"), 0.5, 0.02) * pointsPerInch,
		polyline: supported(graph.GraphKind, "splines", graphValue(g, "splines"), "spline") == "polyline",
		search:   int(number(graphValue(g, "searchsize"), 30, 0)),
	}
}

// Layout lays out a graph.
func Layout(ctx context.Context, g *graph.Graph) (*Result, error) {
	g = g.Root()
	p := readParams(g)
	res := &Result{Graph: g}

	nodes := g.Nodes()
	index := make(map[*graph.Node]int, len(nodes))
	lw := make([]float64, len(nodes)) // sizes in the layout orientation
	lh := make([]float64, len(nodes))
	for i, n := range nodes {
		index[n] = i
		node := NodeResult{Node: n, Shape: nodeShape(nodeValue(g, n, "shape"))}
		node.size(g, p.horizontal)
		node.DrawingStyle = drawingStyle(graph.NodeKind, func(name string) graph.Value { return nodeValue(g, n, name) })
		node.Rounded = node.Rounded && canRound(node.Shape)
		if node.Shape == "point" {
			node.LineStyles = nil
			node.PenWidth = node.layoutWidth()
		}
		res.Nodes = append(res.Nodes, node)
		lw[i], lh[i] = node.W, node.H
		if p.horizontal {
			lw[i], lh[i] = node.H, node.W
		}
	}

	// Edge labels. As in the reference, a graph with an edge label gets a
	// rank between every two of its ranks, half ranksep apart, for the
	// labels to lie on.
	elabels := make([]Text, len(g.Edges()))
	own := make([]bool, len(g.Edges()))
	doubled := false
	for i, e := range g.Edges() {
		obj := label.Object{Graph: g.Name, Edge: true, Tail: e.Tail.Name, Head: e.Head.Name, DirectedEdgeName: g.Directed()}
		elabels[i] = labelOf(edgeValue(g, e, "label"), "", obj, edgeValue(g, e, "fontname"), edgeValue(g, e, "fontcolor"), edgeValue(g, e, "fontsize"))
		own[i] = elabels[i].Present()
		doubled = doubled || own[i]
	}
	ranksep := p.ranksep
	if doubled {
		ranksep = half(ranksep)
	}

	var rankEdges []rankEdge
	ends := make([][2]int, 0, len(g.Edges()))
	// Each edge weighs its weight in the ranking and in the positioning, as
	// the weight of Gansner et al.
	weights := make([]int, 0, len(g.Edges()))
	for _, e := range g.Edges() {
		t, h := index[e.Tail], index[e.Head]
		ends = append(ends, [2]int{t, h})
		weight, err := strconv.Atoi(supported(graph.EdgeKind, "weight", edgeValue(g, e, "weight"), "1"))
		if err != nil {
			weight = 1
		}
		weights = append(weights, weight)
		if t == h || !boolean(edgeValue(g, e, "constraint"), true) {
			continue
		}
		minlen := int(number(edgeValue(g, e, "minlen"), 1, 0))
		if doubled {
			minlen *= 2
		}
		rankEdges = append(rankEdges, rankEdge{tail: t, head: h, minlen: minlen, weight: weight})
	}
	tree := buildClusterTree(g, index)
	var ranks []int
	var err error
	if tree.drawn() || tree.hasRankSets() {
		ranks, err = tree.rank(ctx, rankEdges, p.search)
	} else {
		ranks, err = assignRanks(ctx, len(nodes), rankEdges, p.search)
	}
	if err != nil {
		return nil, err
	}

	// Edges with ports get chains of their own, as labeled edges do, whose
	// ends carry the ports.
	ports := edgePorts(g, res.Nodes, ends, p.rankDir)
	ownChain := make([]bool, len(own))
	for i := range own {
		ownChain[i] = own[i] || hasPort(ports[i])
	}
	rg, chains := buildRanked(ranks, ends, ownChain, weights)
	rg.setPorts(chains, ends, ports, lw, p.horizontal)
	// The label of an edge belongs to the virtual node halfway along its
	// chain.
	labelNode := make([]int, len(g.Edges()))
	labelEdge := map[int]int{}
	for i := range labelNode {
		labelNode[i] = -1
		if own[i] && len(chains[i]) >= 3 {
			labelNode[i] = chains[i][len(chains[i])/2]
			labelEdge[labelNode[i]] = i
		}
	}
	rg.joins = tree.joins()
	if tree.drawn() {
		err = rg.orderClusters(ctx, tree, 24, p.horizontal)
	} else {
		err = rg.order(ctx, 24, p.horizontal)
	}
	if err != nil {
		return nil, err
	}
	if tree.drawn() && doubled && !p.horizontal {
		rg.raiseFlatLabels(tree, own, ports)
	}
	// How far each ranked node reaches left and right of its x, and its
	// height, in the layout orientation.
	left := make([]float64, len(rg.nodes))
	right := make([]float64, len(rg.nodes))
	height := make([]float64, len(rg.nodes))
	labelSize := func(t Text) (along, across float64) {
		// The extent of a label along the ranks' order and across it.
		if p.horizontal {
			return t.Height, t.Width
		}
		return t.Width, t.Height
	}
	virtualHalfSep := math.Floor(half(math.Round(p.nodesep)))
	for v, rn := range rg.nodes {
		i, isLabel := labelEdge[v]
		switch {
		case rn.real >= 0:
			left[v], right[v], height[v] = half(lw[rn.real]), half(lw[rn.real]), lh[rn.real]
		case len(rn.flat) > 0:
			along, across := labelSize(elabels[rg.flats[rn.flat[0]].edge])
			left[v], right[v], height[v] = half(along), half(along), across
		case isLabel:
			// Observed on the reference: on a rank of labels, the edge
			// passes half nodesep plus 2.5 points right of the node's left
			// side, and the label reaches its width plus 2.5 points minus
			// half nodesep beyond; on a rank of nodes, nodesep and the
			// label's width.
			along, across := labelSize(elabels[i])
			if rn.rank%2 == 1 {
				left[v] = half(p.nodesep) + labelPad
				right[v] = along + labelPad - half(p.nodesep)
			} else {
				left[v], right[v] = p.nodesep, along
			}
			height[v] = across
		case doubled && rn.rank%2 == 1:
			left[v], right[v], height[v] = labelRankVirtual/2, labelRankVirtual/2, 1
		case doubled && tree.drawn() && rg.clust[v] != 0 && rn.count == 1:
			// A single chain running inside a cluster needs only its
			// own width on a rank shared with edge labels.
			left[v], right[v], height[v] = 1, 1, 1
		default:
			// Each edge in the chain contributes a whole half-separation
			// on either side of the virtual node.
			extent := float64(float64(rn.count)*virtualHalfSep) + 1
			left[v], right[v], height[v] = extent, extent, 1
		}
	}
	// Loops take room right of their node, as the reference reserves it,
	// from its neighbors and from the border of its cluster: loopGap, the
	// widths of their labels, and nodesep for each loop but the first.
	loopRoom := make([]float64, len(nodes))
	loopLabels := make([]float64, len(ends))
	for i, e := range ends {
		if e[0] != e[1] {
			continue
		}
		if own[i] {
			loopLabels[i], _ = labelSize(elabels[i])
		}
		if loopRoom[e[0]] == 0 {
			loopRoom[e[0]] = loopGap - p.nodesep
		}
		loopRoom[e[0]] += p.nodesep + loopLabels[i]
	}
	for v := range nodes {
		right[v] += loopRoom[v]
	}
	// The labels of loops are as high as their rank.
	for i, e := range ends {
		if e[0] == e[1] && own[i] {
			_, across := labelSize(elabels[i])
			height[e[0]] = max(height[e[0]], across)
		}
	}
	// A labeled flat edge between neighbors keeps them apart by its label.
	for i, e := range ends {
		if !own[i] || chains[i] != nil || e[0] == e[1] {
			continue
		}
		l, r := e[0], e[1]
		if rg.nodes[l].order > rg.nodes[r].order {
			l, r = r, l
		}
		if rg.nodes[r].order-rg.nodes[l].order == 1 {
			along, _ := labelSize(elabels[i])
			if rg.labelSep == nil {
				rg.labelSep = map[[2]int]float64{}
			}
			rg.labelSep[[2]int{l, r}] = max(rg.labelSep[[2]int{l, r}], along)
		}
	}
	var extra func(next int) ([]nsEdge, int)
	if tree.drawn() {
		tree.readLabels()
		extra = func(next int) ([]nsEdge, int) { return tree.xEdges(rg, left, right, next, p.horizontal) }
	}
	xs, err := rg.placeX(ctx, left, right, p.nodesep, doubled, p.search, extra)
	if err != nil {
		return nil, err
	}
	var gaps []float64
	if tree.drawn() {
		gaps = tree.yGaps(rg, height, p.horizontal)
	}
	ys := rg.placeY(height, ranksep, gaps)
	if tree.drawn() {
		tree.boxes(xs, ys, p.horizontal)
	}

	// The drawing in the layout orientation: positions of the ranked nodes.
	pos := make([]Point, len(rg.nodes))
	for v, rn := range rg.nodes {
		pos[v] = Point{xs[v], ys[rn.rank]}
	}
	rt := &router{g: rg, pos: pos, left: left, right: right, ys: ys, nodesep: p.nodesep, ranksep: ranksep, rankDir: p.rankDir, nodes: res.Nodes, labelAlong: map[int]float64{}, ports: ports}
	for v, i := range labelEdge {
		rt.labelAlong[v], _ = labelSize(elabels[i])
	}
	rt.loopLabels = loopLabels
	// The sametail groups: edges with the same tail and sametail value.
	rt.sameTail = map[int][]int{}
	sameTails := map[[2]string][]int{}
	for i, e := range g.Edges() {
		if v := edgeValue(g, e, "sametail"); v.S != "" && ends[i][0] != ends[i][1] {
			k := [2]string{e.Tail.Name, v.S}
			sameTails[k] = append(sameTails[k], i)
		}
	}
	for _, group := range sameTails {
		for _, i := range group {
			rt.sameTail[i] = group
		}
	}
	// Flat labels on the preceding rank and those between neighbors,
	// numbered by pair.
	rt.flatLabels = map[int]flatLabel{}
	flatCount := map[[2]int]int{}
	for i, e := range ends {
		if !own[i] || chains[i] != nil || e[0] == e[1] {
			continue
		}
		l, r := e[0], e[1]
		if rg.nodes[l].order > rg.nodes[r].order {
			l, r = r, l
		}
		if _, raised := rg.raised[i]; raised {
			rt.flatLabels[i] = flatLabel{across: elabels[i].Height}
		} else if rg.flatNeighbors(l, r) {
			along, across := labelSize(elabels[i])
			x := half(pos[l].X + right[l] + pos[r].X - left[r])
			rt.flatLabels[i] = flatLabel{index: flatCount[[2]int{l, r}], x: x, along: along, across: across}
			flatCount[[2]int{l, r}]++
		}
	}
	if tree.drawn() {
		rt.tree = tree
	}
	rt.bandUp = make([]float64, len(rg.ranks))
	rt.bandDn = make([]float64, len(rg.ranks))
	for v, rn := range rg.nodes {
		rt.bandUp[rn.rank] = max(rt.bandUp[rn.rank], height[v]/2)
		rt.bandDn[rn.rank] = max(rt.bandDn[rn.rank], height[v]/2)
	}
	res.Edges = rt.routeEdges(g, ends, chains, p.polyline)

	// Edge labels, in the layout orientation. A label lies on the rank
	// of its node, to the right of the curve. On a rank of nodes the
	// reference clears the curve across the whole band of the rank,
	// including a bend above or below the label itself.
	if len(rg.raised) > 0 {
		for _, cl := range tree.clusters[1:] {
			rt.bandUp[cl.minRank] = max(rt.bandUp[cl.minRank], cl.above)
		}
	}
	labelPos := make([]Point, len(res.Edges))
	// The labels of flat edges stay out of the drawing's box, as in the
	// reference.
	outside := make([]bool, len(res.Edges))
	flatLabels := map[[2]int]int{}
	for i, v := range labelNode {
		res.Edges[i].Label = elabels[i]
		if lv := edgeValue(g, g.Edges()[i], "label"); !lv.HTML {
			e := g.Edges()[i]
			res.Edges[i].LabelText = label.Expand(lv.S, label.Object{Graph: g.Name, Edge: true, Tail: e.Tail.Name, Head: e.Head.Name, DirectedEdgeName: g.Directed()})
		}
		if !own[i] {
			continue
		}
		along, across := labelSize(elabels[i])
		t, h := ends[i][0], ends[i][1]
		switch {
		case rg.raised[i] != 0:
			labelPos[i] = pos[rg.raised[i]]
		case v >= 0:
			y := pos[v].Y
			lo, hi := y-half(across), y+half(across)
			if rank := rg.nodes[v].rank; rank%2 == 0 {
				lo, hi = y-rt.bandDn[rank], y+rt.bandUp[rank]
			}
			x := rightmostAt(res.Edges[i].Points, lo, hi, pos[v].X)
			labelPos[i] = Point{x + half(along), y}
		case t == h:
			// Beyond the far side of the loop.
			x := rightmostAt(res.Edges[i].Points, math.Inf(-1), math.Inf(1), pos[t].X+right[t])
			labelPos[i] = Point{x + half(along), pos[t].Y}
		case rt.flatLabels[i].portPos != nil:
			labelPos[i] = *rt.flatLabels[i].portPos
		case len(chains[i]) == 2:
			// No intermediate rank holds this label. It can be placed
			// in the external-label pass once the edge has been routed.
			outside[i] = true
		default:
			// A flat edge: centered between its ends, above the edge; the
			// label of a second flat edge between them goes below it.
			l, r := t, h
			if rg.nodes[l].order > rg.nodes[r].order {
				l, r = r, l
			}
			x := half(pos[l].X + right[l] + pos[r].X - left[r])
			if pt, ph := rt.ports[i][0], rt.ports[i][1]; pt.set || ph.set {
				// With a port, as observed on the reference: below the
				// rank when a port lies below the center of its node,
				// else above it, and above the edge where the edge passes
				// higher; the drawing's box holds the label.
				y := pos[l].Y
				if (pt.set && pt.off.Y < 0) || (ph.set && ph.off.Y < 0) {
					labelPos[i] = Point{x, y - flatPortBelow - half(across)}
				} else {
					bottom := max(y+flatPortAbove, highestAt(res.Edges[i].Points, x-half(along), x+half(along), y))
					labelPos[i] = Point{x, bottom + half(across)}
				}
				continue
			}
			// The reference lifts the first label by half its text height
			// plus the gap, even in LR and RL. Further labels alternate
			// below and above the edge.
			dy := half(elabels[i].Height) + flatLabelLift
			if k := flatLabels[[2]int{l, r}]; k > 0 {
				sign, level := flatLevel(k)
				if sign < 0 {
					level--
				}
				dy = sign * (dy + float64(float64(level)*(across+6)))
			}
			flatLabels[[2]int{l, r}]++
			labelPos[i] = Point{x, pos[l].Y + dy}
			outside[i] = true
		}
	}

	// The bounding box of nodes, edges and arrowheads, in the layout
	// orientation.
	minP := Point{math.Inf(1), math.Inf(1)}
	maxP := Point{math.Inf(-1), math.Inf(-1)}
	grow := func(lo, hi Point) {
		minP = Point{min(minP.X, lo.X), min(minP.Y, lo.Y)}
		maxP = Point{max(maxP.X, hi.X), max(maxP.Y, hi.Y)}
	}
	for i := range nodes {
		c := pos[i]
		grow(Point{c.X - half(lw[i]), c.Y - half(lh[i])}, Point{c.X + half(lw[i]), c.Y + half(lh[i])})
	}
	for _, e := range res.Edges {
		for _, seg := range segments(e.Points) {
			grow(cubicExtent(seg))
		}
		for _, a := range []Arrow{e.Head, e.Tail} {
			if a.Shape != "" {
				for _, q := range ArrowPolygon(a) {
					grow(q, q)
				}
			}
		}
	}
	for i, e := range res.Edges {
		if e.Label.Present() && !outside[i] {
			along, across := labelSize(e.Label)
			d := Point{half(along), half(across)}
			grow(sub(labelPos[i], d), add(labelPos[i], d))
		}
	}
	for _, cl := range tree.clusters[1:] {
		// The drawing keeps clusterMargin around the boxes.
		m := Point{clusterMargin, clusterMargin}
		grow(sub(cl.box[0], m), add(cl.box[1], m))
	}
	if len(nodes) == 0 {
		minP, maxP = Point{}, Point{}
	}
	layoutW, layoutH := maxP.X-minP.X, maxP.Y-minP.Y
	final := func(q Point) Point {
		return p.orient(sub(q, minP), layoutH)
	}
	for i := range nodes {
		c := final(pos[i])
		res.Nodes[i].X, res.Nodes[i].Y = c.X, c.Y
	}
	for i := range res.Edges {
		e := &res.Edges[i]
		for j := range e.Points {
			e.Points[j] = final(e.Points[j])
		}
		for _, a := range []*Arrow{&e.Head, &e.Tail} {
			if a.Shape != "" {
				a.Base, a.Tip = final(a.Base), final(a.Tip)
			}
		}
		e.LabelPos = final(labelPos[i])
		e.TailEnd, e.HeadEnd, e.middle = final(e.TailEnd), final(e.HeadEnd), final(e.middle)
	}
	for _, cl := range tree.clusters[1:] {
		a, b := final(cl.box[0]), final(cl.box[1])
		cr := ClusterResult{
			Graph: cl.g, Label: cl.label,
			DrawingStyle: drawingStyle(graph.GraphKind, func(name string) graph.Value { return graphValue(cl.g, name) }),
			X0:           min(a.X, b.X), Y0: min(a.Y, b.Y), X1: max(a.X, b.X), Y1: max(a.Y, b.Y),
		}
		if cl.label.Present() {
			cr.LabelPos = Point{half(cr.X0 + cr.X1), cr.Y1 - half(cl.labelH)}
			left, right := cr.X0+half(cl.labelW), cr.X1-half(cl.labelW)
			if p.reverse {
				if p.horizontal {
					left, right = right, left
				} else {
					cr.LabelPos.Y = cr.Y0 + half(cl.labelH)
				}
			}
			switch cl.labelJust {
			case "l":
				cr.LabelPos.X = left
			case "r":
				cr.LabelPos.X = right
			}
		}
		res.Clusters = append(res.Clusters, cr)
	}
	res.Width, res.Height = layoutW, layoutH
	if p.horizontal {
		res.Width, res.Height = layoutH, layoutW
	}
	placeExternalLabels(g, res, chains, p.rankDir)
	placeGraphLabel(g, res)
	return res, nil
}

// rightmostAt returns the largest x of a piecewise cubic curve between
// heights lo and hi, or def when the curve does not reach them.
func rightmostAt(pts []Point, lo, hi, def float64) float64 {
	x, found := math.Inf(-1), false
	for _, seg := range segments(pts) {
		const steps = 64
		for k := 0; k <= steps; k++ {
			q := cubic(seg, float64(k)/steps)
			if q.Y >= lo && q.Y <= hi {
				x, found = max(x, q.X), true
			}
		}
	}
	if !found {
		return def
	}
	return x
}

// highestAt returns the highest y of a curve where its x lies between lo
// and hi, or def when it does not reach there.
func highestAt(pts []Point, lo, hi, def float64) float64 {
	y, found := math.Inf(-1), false
	for _, seg := range segments(pts) {
		const steps = 64
		for k := 0; k <= steps; k++ {
			q := cubic(seg, float64(k)/steps)
			if q.X >= lo && q.X <= hi {
				y, found = max(y, q.Y), true
			}
		}
	}
	if !found {
		return def
	}
	return y
}

// placeGraphLabel puts the graph label below the drawing, centered or at
// the side that labeljust names; the drawing grows by the label's height and
// margins, and widens when the label is wider.
func placeGraphLabel(g *graph.Graph, res *Result) {
	v := graphValue(g, "label")
	if v.S == "" || v.HTML {
		return
	}
	text := makeText(v.S, label.Object{Graph: g.Name}, graphValue(g, "fontname"), graphValue(g, "fontcolor"), graphValue(g, "fontsize"))
	if len(text.Lines) == 0 {
		return
	}
	lw, lh := text.Width+labelMarginX, text.Height+labelMarginY
	shift := Point{0, lh}
	if lw > res.Width {
		shift.X = (lw - res.Width) / 2
		res.Width = lw
	}
	res.translate(shift)
	res.Height += lh
	res.Label = text
	res.LabelPos = Point{res.Width / 2, lh / 2}
	switch supported(graph.GraphKind, "labeljust", graphValue(g, "labeljust"), "c") {
	case "l":
		res.LabelPos.X = half(lw)
	case "r":
		res.LabelPos.X = res.Width - half(lw)
	}
}

// translate moves every node, edge and cluster of the drawing by d.
func (res *Result) translate(d Point) {
	for i := range res.Clusters {
		c := &res.Clusters[i]
		c.X0, c.Y0, c.X1, c.Y1 = c.X0+d.X, c.Y0+d.Y, c.X1+d.X, c.Y1+d.Y
		c.LabelPos = add(c.LabelPos, d)
	}
	for i := range res.Nodes {
		res.Nodes[i].X += d.X
		res.Nodes[i].Y += d.Y
	}
	for i := range res.Edges {
		e := &res.Edges[i]
		for j := range e.Points {
			e.Points[j] = add(e.Points[j], d)
		}
		for _, a := range []*Arrow{&e.Head, &e.Tail} {
			if a.Shape != "" {
				a.Base, a.Tip = add(a.Base, d), add(a.Tip, d)
			}
		}
		e.TailEnd, e.HeadEnd, e.middle = add(e.TailEnd, d), add(e.HeadEnd, d), add(e.middle, d)
		e.LabelPos = add(e.LabelPos, d)
		e.XLabelPos, e.HeadLabelPos, e.TailLabelPos = add(e.XLabelPos, d), add(e.HeadLabelPos, d), add(e.TailLabelPos, d)
	}
	for i := range res.Nodes {
		res.Nodes[i].XLabelPos = add(res.Nodes[i].XLabelPos, d)
	}
}
