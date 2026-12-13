// SPDX-License-Identifier: MIT
// Provenance: paper Gansner, Koutsofios, North, Vo 1993, A Technique for Drawing Directed Graphs, section 3
// Provenance: observed dot 16.1.0

package layout

import (
	"cmp"
	"context"
	"math"
	"slices"
)

// rnode is a node of the ranked graph: a real node or a virtual node that
// carries an edge across a rank or holds the label of a flat edge.
type rnode struct {
	real  int // index of the real node, -1 for a virtual node
	count int // for a virtual node, the number of edges it carries
	rank  int
	order int
	comp  int
	up    []int // redges to the rank above
	down  []int // redges to the rank below
	flat  []int // flat edges, by index into ranked.flats
	// fixed nodes keep their place in the order: the nodes around a
	// cluster that is being ordered.
	fixed bool
	// skeleton nodes stand for a cluster on one rank while its parent is
	// ordered.
	skeleton bool
}

func (n *rnode) flatLabel() bool {
	return n.real < 0 && len(n.flat) > 0
}

// redge joins nodes of adjacent ranks, from the upper to the lower one. One
// redge may stand for several parallel edges.
type redge struct {
	upper, lower int
	count        int
	// weight is the sum of the weights of the edges it stands for.
	weight int
	// upperPort and lowerPort are how far the ends of an edge with ports
	// lie from the centers of their nodes along the rank; upperAt and
	// lowerAt are the same as fractions of the nodes' widths, which place
	// the ends within their nodes for the order.
	upperPort, lowerPort float64
	upperAt, lowerAt     float64
}

// upperPos and lowerPos are where the ends of a redge lie in the order.
func (g *ranked) upperPos(e redge) float64 { return float64(g.nodes[e.upper].order) + e.upperAt }
func (g *ranked) lowerPos(e redge) float64 { return float64(g.nodes[e.lower].order) + e.lowerAt }

// flatEdge joins two nodes of the same rank; the order keeps left before
// right. edge is the index of the edge it stands for, and leftPort and
// rightPort are how far its ports lie from the centers of its nodes along
// the rank.
type flatEdge struct {
	left, right         int
	edge                int
	leftPort, rightPort float64
	// weight is the weight of the edge.
	weight int
}

// ranked is the graph that the order and the positions work on.
type ranked struct {
	nodes  []rnode
	edges  []redge
	flats  []flatEdge
	ranks  [][]int // node ids by rank, in order
	nComps int
	// clust is the innermost cluster of each node, when the graph has
	// clusters.
	clust []int
	// startSkeletons makes the initial order start from the skeleton nodes
	// as well, as it does at the root of a graph with clusters.
	startSkeletons bool
	// joins are pairs of nodes in one rank subgraph: they belong to the same
	// component, as the reference merges them when it ranks.
	joins [][2]int
	// labelSep is the room that the label of a flat edge needs between two
	// neighbors, by left and right node.
	labelSep map[[2]int]float64
	// raised maps a flat edge to its label node on the preceding rank.
	raised map[int]int
}

func (g *ranked) addEdge(upper, lower, count int) {
	g.edges = append(g.edges, redge{upper: upper, lower: lower, count: count})
	i := len(g.edges) - 1
	g.nodes[upper].down = append(g.nodes[upper].down, i)
	g.nodes[lower].up = append(g.nodes[lower].up, i)
}

// chainKey identifies the parallel edges that share a chain of virtual
// nodes: the same upper and lower real nodes.
type chainKey struct{ upper, lower int }

// buildRanked creates the ranked graph from the real nodes and their ranks,
// and the chains of the edges: chains[i] lists the ranked nodes of edge i
// from its upper to its lower end (nil for loops and flat edges). Edge i
// has a chain of its own when own[i] is set, as a labeled edge does, and
// shares it with the edges between the same nodes otherwise. weights holds
// the weight of each edge, or is nil when every edge weighs 1.
func buildRanked(rank []int, edges [][2]int, own []bool, weights []int) (*ranked, [][]int) {
	g := &ranked{}
	for v, r := range rank {
		g.nodes = append(g.nodes, rnode{real: v, rank: r})
	}
	weightOf := func(i int) int {
		if weights == nil {
			return 1
		}
		return weights[i]
	}
	chains := make([][]int, len(edges))
	shared := map[chainKey][]int{}
	var sharedOrder []chainKey
	count := map[chainKey]int{}
	weight := map[chainKey]int{}
	// Edges are taken by tail, then by head, in node order, then in edge
	// order, as the reference builds them: a reversed edge gets its chain
	// with its tail.
	byTail := make([]int, len(edges))
	for i := range byTail {
		byTail[i] = i
	}
	slices.SortStableFunc(byTail, func(a, b int) int {
		if edges[a][0] != edges[b][0] {
			return edges[a][0] - edges[b][0]
		}
		return edges[a][1] - edges[b][1]
	})
	for _, i := range byTail {
		e := edges[i]
		t, h := e[0], e[1]
		if t == h {
			continue
		}
		if rank[t] == rank[h] {
			g.flats = append(g.flats, flatEdge{left: t, right: h, edge: i, weight: weightOf(i)})
			fi := len(g.flats) - 1
			g.nodes[t].flat = append(g.nodes[t].flat, fi)
			g.nodes[h].flat = append(g.nodes[h].flat, fi)
			continue
		}
		upper, lower := t, h
		if rank[t] > rank[h] {
			upper, lower = h, t
		}
		k := chainKey{upper, lower}
		if own != nil && own[i] {
			// A chain of its own: a key that no other edge has.
			k = chainKey{upper, -1 - i}
		}
		weight[k] += weightOf(i)
		if c, ok := shared[k]; ok {
			chains[i] = c
			count[k]++
			continue
		}
		chain := []int{upper}
		for r := rank[upper] + 1; r < rank[lower]; r++ {
			g.nodes = append(g.nodes, rnode{real: -1, rank: r})
			chain = append(chain, len(g.nodes)-1)
		}
		chain = append(chain, lower)
		shared[k] = chain
		sharedOrder = append(sharedOrder, k)
		count[k] = 1
		chains[i] = chain
	}
	for _, k := range sharedOrder {
		chain := shared[k]
		for j := 0; j+1 < len(chain); j++ {
			g.addEdge(chain[j], chain[j+1], count[k])
			g.edges[len(g.edges)-1].weight = weight[k]
		}
		for _, v := range chain[1 : len(chain)-1] {
			g.nodes[v].count = count[k]
		}
	}
	maxRank := 0
	for _, n := range g.nodes {
		maxRank = max(maxRank, n.rank)
	}
	g.ranks = make([][]int, maxRank+1)
	return g, chains
}

// order assigns the order of the nodes within their ranks: each connected
// component gets an initial order by a breadth-first search, then iterations
// of the weighted median and transposition heuristics; components are placed
// left to right in the order of their first real node. mirror reverses the
// order within each component.
func (g *ranked) order(ctx context.Context, maxIter int, mirror bool) error {
	comps := g.components()
	g.nComps = len(comps)
	for _, comp := range comps {
		best, err := g.componentOrder(ctx, comp, maxIter)
		if err != nil {
			return err
		}
		for r, nodes := range best {
			if mirror {
				// With rankdir=LR the reference mirrors each component, so
				// that the first node of a rank ends up at the top.
				slices.Reverse(nodes)
			}
			g.ranks[r] = append(g.ranks[r], nodes...)
		}
	}
	for _, nodes := range g.ranks {
		for i, v := range nodes {
			g.nodes[v].order = i
		}
	}
	return nil
}

// components returns the connected components of the ranked graph, each as
// its nodes in increasing order, ordered by their first node.
func (g *ranked) components() [][]int {
	var edges []rankEdge
	for _, e := range g.edges {
		edges = append(edges, rankEdge{tail: e.upper, head: e.lower})
	}
	for _, f := range g.flats {
		edges = append(edges, rankEdge{tail: f.left, head: f.right})
	}
	for _, j := range g.joins {
		edges = append(edges, rankEdge{tail: j[0], head: j[1]})
	}
	comps := components(len(g.nodes), edges)
	for i, c := range comps {
		for _, v := range c {
			g.nodes[v].comp = i
		}
	}
	return comps
}

// neighbors returns the nodes adjacent to v in the order a search visits
// them: below, then above, then on its rank.
func (g *ranked) neighbors(v int) []int {
	var ns []int
	for _, e := range g.nodes[v].down {
		ns = append(ns, g.edges[e].lower)
	}
	for _, e := range g.nodes[v].up {
		ns = append(ns, g.edges[e].upper)
	}
	for _, f := range g.nodes[v].flat {
		fe := g.flats[f]
		if g.nodes[fe.left].skeleton || g.nodes[fe.right].skeleton {
			continue // a cluster is not reached sideways
		}
		if fe.left == v {
			ns = append(ns, fe.right)
		} else {
			ns = append(ns, fe.left)
		}
	}
	return ns
}

type orderStart int

const (
	fromSources orderStart = iota
	fromSinks
	fromClusters // visit neighbors in both directions
)

// initialOrder visits a component's sources in depth-first search order,
// then places the nodes reached from each source by breadth-first search.
// A search from sinks follows the edges in the opposite direction.
func (g *ranked) initialOrder(comp, search []int, startAt orderStart) [][]int {
	ranks := make([][]int, len(g.ranks))
	seen := make(map[int]bool, len(comp))
	var queue []int
	visit := func(start int) {
		if seen[start] {
			return
		}
		seen[start] = true
		queue = append(queue[:0], start)
		for len(queue) > 0 {
			v := queue[0]
			queue = queue[1:]
			ranks[g.nodes[v].rank] = append(ranks[g.nodes[v].rank], v)
			for _, w := range g.neighbors(v) {
				if startAt == fromSources && g.nodes[w].rank < g.nodes[v].rank || startAt == fromSinks && g.nodes[w].rank > g.nodes[v].rank {
					continue
				}
				if !seen[w] && !g.nodes[w].fixed {
					seen[w] = true
					queue = append(queue, w)
				}
			}
		}
	}
	for _, v := range search {
		n := &g.nodes[v]
		if startAt != fromSinks && len(n.up) == 0 || startAt == fromSinks && len(n.down) == 0 || g.startSkeletons && n.skeleton {
			visit(v)
		}
	}
	for _, v := range comp {
		visit(v)
	}
	return ranks
}

// searchOrder returns the nodes of a component in the order of a
// depth-first search from its first node, along the edges down before those
// up.
func (g *ranked) searchOrder(comp []int) []int {
	seq := make([]int, 0, len(comp))
	// The nodes outside the component, as those around a cluster, are not
	// searched.
	seen := make(map[int]bool, len(comp))
	inComp := make(map[int]bool, len(comp))
	for _, v := range comp {
		inComp[v] = true
	}
	type frame struct {
		ns   []int
		next int
	}
	for _, root := range comp {
		if seen[root] {
			continue
		}
		seen[root] = true
		seq = append(seq, root)
		stack := []frame{{g.neighbors(root), 0}}
		for len(stack) > 0 {
			f := &stack[len(stack)-1]
			if f.next >= len(f.ns) {
				stack = stack[:len(stack)-1]
				continue
			}
			w := f.ns[f.next]
			f.next++
			if !seen[w] && inComp[w] {
				seen[w] = true
				seq = append(seq, w)
				stack = append(stack, frame{g.neighbors(w), 0})
			}
		}
	}
	return seq
}

// componentOrder compares orders reached from the sources and sinks,
// then refines the best one. A crossing-free order needs no further pass.
func (g *ranked) componentOrder(ctx context.Context, comp []int, maxIter int) ([][]int, error) {
	search := g.searchOrder(comp)
	if g.startSkeletons {
		return g.mincross(ctx, g.initialOrder(comp, search, fromClusters), maxIter)
	}
	best := rankOrder{crossings: math.MaxInt}
	for _, start := range []orderStart{fromSources, fromSinks} {
		ranks := g.initialOrder(comp, search, start)
		if err := g.sweep(ctx, ranks, min(maxIter, 4), mincrossOpts, &best); err != nil {
			return nil, err
		}
		if best.crossings == 0 {
			return best.ranks, nil
		}
	}
	if err := g.sweep(ctx, cloneRanks(best.ranks), maxIter, mincrossOpts, &best); err != nil {
		return nil, err
	}
	return best.ranks, nil
}

type rankOrder struct {
	ranks     [][]int
	crossings int
}

// mincrossOptions are the details of the heuristics that the paper leaves
// open; they are chosen to follow the reference.
type mincrossOptions struct {
	// Each mask covers a cycle of four sweeps, starting downwards.
	// tieReverse exchanges equal medians and equalSwap transposes pairs
	// with equal crossing counts.
	tieReverse, equalSwap int
	// adjacentTies exchanges equal medians on successive scans of the rank.
	adjacentTies bool
	// keepEqual replaces the best order by a later one with as many
	// crossings.
	keepEqual bool
	// initialTranspose runs transpose on the initial order.
	initialTranspose bool
	// minQuit stops after that many iterations without improvement.
	minQuit int
}

var mincrossOpts = mincrossOptions{tieReverse: 0b0011, equalSwap: 0b1100, adjacentTies: true, keepEqual: true, initialTranspose: true, minQuit: 8}

// A cluster has fixed neighbors. Refine its existing order in a single
// pass, alternating the direction of ties around those fixed slots.
func (g *ranked) mincross(ctx context.Context, ranks [][]int, maxIter int) ([][]int, error) {
	o := mincrossOptions{tieReverse: 0b0101, equalSwap: 0b1111, keepEqual: true, initialTranspose: true, minQuit: math.MaxInt}
	best := rankOrder{crossings: math.MaxInt}
	err := g.sweep(ctx, cloneRanks(ranks), maxIter, o, &best)
	return best.ranks, err
}

// sweep refines a starting order, keeping the best across starts.
func (g *ranked) sweep(ctx context.Context, cur [][]int, maxIter int, o mincrossOptions, best *rankOrder) error {
	g.enforceFlat(cur)
	g.setOrder(cur)
	if o.initialTranspose {
		g.transpose(cur, false)
	}
	save := func(c int) {
		if c < best.crossings || o.keepEqual && c == best.crossings {
			best.ranks, best.crossings = cloneRanks(cur), c
		}
	}
	save(g.crossings(cur))
	for i, stale := 0, 0; i < maxIter && best.crossings > 0 && stale < o.minQuit; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		phase := 1 << (i % 4)
		g.wmedian(cur, i, o.tieReverse&phase != 0, o.adjacentTies)
		g.transpose(cur, o.equalSwap&phase != 0)
		c := g.crossings(cur)
		stale++
		if c < best.crossings {
			stale = 0
		}
		save(c)
	}
	return nil
}

func cloneRanks(ranks [][]int) [][]int {
	out := make([][]int, len(ranks))
	for i, r := range ranks {
		out[i] = slices.Clone(r)
	}
	return out
}

func (g *ranked) setOrder(ranks [][]int) {
	for _, nodes := range ranks {
		for i, v := range nodes {
			g.nodes[v].order = i
		}
	}
}

// wmedian sorts each rank by the weighted median of the positions of its
// neighbors in the previous rank: going down on even iterations, up on odd
// ones. Nodes without neighbors there keep their positions; with
// reverseTies, nodes with equal medians swap their relative order.
func (g *ranked) wmedian(ranks [][]int, iter int, reverseTies, adjacent bool) {
	down := iter%2 == 0
	n := len(ranks)
	for k := 1; k < n; k++ {
		r := k
		if !down {
			r = n - 1 - k
		}
		nodes := ranks[r]
		if len(nodes) < 2 {
			continue
		}
		// Sort only nodes with a median, leaving the other slots in place.
		type entry struct {
			node   int
			median float64
		}
		var movable []entry
		var slots []int
		for i, v := range nodes {
			if !g.nodes[v].fixed {
				if m := g.median(v, down); m >= 0 {
					movable = append(movable, entry{v, m})
					slots = append(slots, i)
				}
			}
		}
		if reverseTies && adjacent {
			for range len(nodes) {
				swapped := false
				for i := 0; i+1 < len(movable); i++ {
					a, b := movable[i], movable[i+1]
					if a.median >= b.median {
						movable[i], movable[i+1] = b, a
						swapped = true
					}
				}
				if !swapped {
					break
				}
			}
		} else {
			if reverseTies {
				slices.Reverse(movable)
			}
			slices.SortStableFunc(movable, func(a, b entry) int { return cmp.Compare(a.median, b.median) })
		}
		for i, e := range movable {
			nodes[slots[i]] = e.node
		}
		g.enforceFlatRank(nodes)
		for i, v := range nodes {
			g.nodes[v].order = i
		}
	}
}

// median returns the weighted median of the positions of v's neighbors in
// the rank above (down) or below, or -1 when it has none (section 3).
func (g *ranked) median(v int, down bool) float64 {
	var pos []float64
	if down {
		if len(g.nodes[v].up) == 1 {
			return g.upperPos(g.edges[g.nodes[v].up[0]])
		}
		for _, e := range g.nodes[v].up {
			pos = append(pos, g.upperPos(g.edges[e]))
		}
	} else {
		if len(g.nodes[v].down) == 1 {
			return g.lowerPos(g.edges[g.nodes[v].down[0]])
		}
		for _, e := range g.nodes[v].down {
			pos = append(pos, g.lowerPos(g.edges[e]))
		}
	}
	slices.Sort(pos)
	m := len(pos) / 2
	switch {
	case len(pos) == 0:
		return -1
	case len(pos)%2 == 1:
		return pos[m]
	case len(pos) == 2:
		return (pos[0] + pos[1]) / 2
	}
	left := pos[m-1] - pos[0]
	right := pos[len(pos)-1] - pos[m]
	if left+right == 0 {
		return (pos[m-1] + pos[m]) / 2
	}
	return (float64(pos[m-1]*right) + float64(pos[m]*left)) / (left + right)
}

// transpose swaps adjacent nodes while that reduces crossings; with equal
// set, it also swaps nodes whose crossings are equal and not zero, which
// helps leave local minima.
func (g *ranked) transpose(ranks [][]int, equal bool) {
	for improved := true; improved; {
		improved = false
		for r := range ranks {
			nodes := ranks[r]
			for i := 0; i+1 < len(nodes); i++ {
				v, w := nodes[i], nodes[i+1]
				if g.flatBetween(v, w) || g.nodes[v].fixed || g.nodes[w].fixed {
					continue
				}
				c0 := g.pairCrossings(v, w)
				c1 := g.pairCrossings(w, v)
				if c1 < c0 || equal && c0 > 0 && c1 == c0 {
					nodes[i], nodes[i+1] = w, v
					g.nodes[v].order, g.nodes[w].order = i+1, i
					if c1 < c0 {
						improved = true
					}
				}
			}
		}
	}
}

// flatBetween reports whether a flat edge joins v and w.
func (g *ranked) flatBetween(v, w int) bool {
	for _, f := range g.nodes[v].flat {
		fe := g.flats[f]
		if fe.left == w || fe.right == w {
			return true
		}
	}
	return false
}

// pairCrossings counts the crossings between the edges of v and those of w,
// with v left of w, towards both neighboring ranks.
func (g *ranked) pairCrossings(v, w int) int {
	count := func(ev, ew []int, other func(redge) float64) int {
		var c int
		for _, a := range ev {
			pa := other(g.edges[a])
			for _, b := range ew {
				if pb := other(g.edges[b]); pb < pa {
					c += g.edges[a].count * g.edges[b].count
				}
			}
		}
		return c
	}
	return count(g.nodes[v].up, g.nodes[w].up, g.upperPos) + count(g.nodes[v].down, g.nodes[w].down, g.lowerPos)
}

// crossings counts the weighted crossings of an order.
func (g *ranked) crossings(ranks [][]int) int {
	g.setOrder(ranks)
	var total int
	for r := 0; r+1 < len(ranks); r++ {
		var es []redge
		for _, v := range ranks[r] {
			for _, e := range g.nodes[v].down {
				es = append(es, g.edges[e])
			}
		}
		for i, a := range es {
			ua, la := g.upperPos(a), g.lowerPos(a)
			for _, b := range es[i+1:] {
				ub, lb := g.upperPos(b), g.lowerPos(b)
				if (ua < ub && la > lb) || (ua > ub && la < lb) {
					total += a.count * b.count
				}
			}
		}
	}
	return total
}

// enforceFlat keeps the left end of every flat edge before its right end.
func (g *ranked) enforceFlat(ranks [][]int) {
	for _, nodes := range ranks {
		g.enforceFlatRank(nodes)
	}
}

// enforceFlatRank reorders a rank so that every flat edge goes left to
// right, moving as little as possible: a stable topological order.
func (g *ranked) enforceFlatRank(nodes []int) {
	if len(g.flats) == 0 {
		return
	}
	index := map[int]int{}
	for i, v := range nodes {
		index[v] = i
	}
	indeg := map[int]int{}
	for _, v := range nodes {
		for _, f := range g.nodes[v].flat {
			fe := g.flats[f]
			if fe.left == v {
				if _, ok := index[fe.right]; ok {
					indeg[fe.right]++
				}
			}
		}
	}
	placed := map[int]bool{}
	out := make([]int, 0, len(nodes))
	for len(out) < len(nodes) {
		progress := false
		for _, v := range nodes {
			if placed[v] || indeg[v] > 0 {
				continue
			}
			placed[v] = true
			out = append(out, v)
			progress = true
			for _, f := range g.nodes[v].flat {
				fe := g.flats[f]
				if fe.left == v {
					indeg[fe.right]--
				}
			}
			break
		}
		if !progress { // a cycle of flat edges: keep the rest as it is
			for _, v := range nodes {
				if !placed[v] {
					placed[v] = true
					out = append(out, v)
				}
			}
		}
	}
	copy(nodes, out)
}
