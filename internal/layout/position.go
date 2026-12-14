// SPDX-License-Identifier: MIT
// Provenance: paper Gansner, Koutsofios, North, Vo 1993, A Technique for Drawing Directed Graphs, sections 2.3, 4
// Provenance: observed dot 16.1.0

package layout

import (
	"cmp"
	"context"
	"math"
	"slices"
)

// omegaTable weighs the edges of the auxiliary graph by how many of their
// ends are virtual nodes. An edge between a real and a virtual node usually
// pulls as much as one between real nodes.
var omegaTable = [3]int{1, 1, 8}

func (n *rnode) isLeaf() bool {
	return n.real >= 0 && len(n.up)+len(n.down)+len(n.flat) == 1
}

// placeX assigns integer x coordinates by the network simplex on the
// auxiliary graph of section 4.2: an extra node for each edge pulls its ends
// together with weight omega times the weights of the edges it stands for, its
// ports rather than its nodes when it has ports (the offsets δ of section
// 4), and an
// edge between neighbors in a rank keeps them apart by how far they reach
// towards each other (half their widths, for nodes centered on their x) plus
// nodesep, rounded. extra, when not nil, adds nodes from next on and
// their edges; the result holds their x coordinates after those of the
// ranked nodes.
func (g *ranked) placeX(ctx context.Context, left, right []float64, nodesep float64, doubled bool, search int, extra func(next int) ([]nsEdge, int)) ([]float64, error) {
	n := len(g.nodes)
	var edges []nsEdge
	next := n
	omega := func(e redge) int {
		virt := 0
		if g.nodes[e.upper].real < 0 {
			virt++
		}
		if g.nodes[e.lower].real < 0 {
			virt++
		}
		if doubled && g.nComps == 1 && virt == 1 {
			// The reference centers a junction between its leaves.
			// On a branch with one intermediate node, use the factor
			// of 2 from section 4.2 on the leaf half to keep that node
			// in line with the leaf while balancing the junction.
			leaf, mid := &g.nodes[e.upper], &g.nodes[e.lower]
			if leaf.real < 0 {
				leaf, mid = mid, leaf
			}
			if leaf.isLeaf() &&
				g.nodes[g.edges[mid.up[0]].upper].real >= 0 &&
				g.nodes[g.edges[mid.down[0]].lower].real >= 0 {
				return 2
			}
		}
		return omegaTable[virt]
	}
	// With the ports pu and pv, the edges to the ends get the lengths m-pu
	// and m-pv, m the larger of the two: the cost becomes
	// |(xu+pu) - (xv+pv)| plus a constant.
	pull := func(a, b int, pu, pv float64, w int) {
		u, v := int(math.Round(pu)), int(math.Round(pv))
		m := max(u, v)
		edges = append(edges,
			nsEdge{tail: next, head: a, minlen: m - u, weight: w},
			nsEdge{tail: next, head: b, minlen: m - v, weight: w})
		next++
	}
	// As observed, the reference lists the edges of the auxiliary graph by
	// the rank and the order of their upper ends: the network simplex breaks
	// its ties between them in this order.
	byUpper := make([]int, len(g.edges))
	for k := range byUpper {
		byUpper[k] = k
	}
	slices.SortStableFunc(byUpper, func(a, b int) int {
		u, v := g.nodes[g.edges[a].upper], g.nodes[g.edges[b].upper]
		return cmp.Or(cmp.Compare(u.rank, v.rank), cmp.Compare(u.order, v.order))
	})
	for _, k := range byUpper {
		e := g.edges[k]
		pull(e.upper, e.lower, e.upperPort, e.lowerPort, omega(e)*e.weight)
	}
	for _, f := range g.flats {
		if v, ok := g.raised[f.edge]; ok {
			// Pull each end toward the near side of the label.
			l, r := f.left, f.right
			if g.nodes[l].order > g.nodes[r].order {
				l, r = r, l
			}
			pull(l, v, right[l], -left[v], f.weight)
			pull(v, r, right[v], -left[r], f.weight)
		} else {
			pull(f.left, f.right, f.leftPort, f.rightPort, f.weight)
		}
	}
	for rank, nodes := range g.ranks {
		for i := 0; i+1 < len(nodes); i++ {
			v, w := nodes[i], nodes[i+1]
			gap := nodesep
			if doubled && rank%2 == 1 {
				// Real nodes and flat labels each contribute one pad.
				// The widths of chains already include the adjustment.
				if g.nodes[v].real >= 0 || len(g.nodes[v].flat) > 0 {
					gap += labelPad - half(nodesep)
				}
				if g.nodes[w].real >= 0 || len(g.nodes[w].flat) > 0 {
					gap += labelPad - half(nodesep)
				}
			}
			sep := int(math.Round(right[v] + left[w] + gap))
			// A flat edge in a cluster keeps the normal separation
			// even when the two nodes lie on a rank of labels.
			if doubled && rank%2 == 1 && extra != nil && g.flatBetween(v, w) {
				gap = nodesep
				sep = int(right[v] + left[w] + gap)
			}
			if label := g.labelSep[[2]int{v, w}]; label > 0 {
				// For a labeled flat edge the reference takes the whole
				// points of the two extents together and rounds the
				// separation and the label width separately.
				sep = int(right[v]+left[w]) + int(math.Round(gap)) + int(math.Round(label))
			}
			edges = append(edges, nsEdge{tail: v, head: w, minlen: sep, weight: 0})
		}
	}
	if extra != nil {
		es, end := extra(next)
		// With a flat label on the preceding rank, balance the cluster
		// borders before the chains they enclose.
		if len(g.raised) > 0 {
			edges = append(es, edges...)
		} else {
			edges = append(edges, es...)
		}
		next = end
	}
	total := next
	if total == 0 {
		return nil, nil
	}
	var tree *xTree
	if extra == nil {
		tree = g.initialXTree(edges, byUpper, total)
	}
	var sol []int
	var err error
	if tree != nil {
		sol, err = newSimplex(ctx, total, edges, search).solveFrom(tree, balanceLeftRight)
	} else {
		sol, err = solveConnected(ctx, total, edges, search, balanceLeftRight)
	}
	if err != nil {
		return nil, err
	}
	x := make([]float64, total)
	for v := range total {
		x[v] = float64(sol[v])
	}
	return x, nil
}

type xTree struct {
	rank            []int
	pivots, balance []int
}

// initialXTree builds the initial feasible tree that section 4.3 of Gansner
// et al. gives for the auxiliary graph of placeX, whose edges are the two
// edges of each ranked edge, in the order byUpper, then those of each flat
// edge, then the separations rank by rank:
//   - each rank is packed from the left, with its separations in the tree;
//   - for each pair of adjacent ranks, both edges of one edge f between them
//     are in the tree, which places the lower rank under the upper one. As
//     observed, f is the edge whose ends lie closest along the rank with
//     every rank packed and none shifted yet, as when the search of section
//     2.3 grows the tree down from the top rank and moves it to meet each
//     next rank. A tie goes to the edge from the leftmost upper end, then to
//     the leftmost lower end;
//   - every other edge has its edge to its leftmost end in the tree, to its
//     lower or right end when both ends are at the same x.
//
// The balance order usually takes the connecting edges first, then the rank
// separations and the remaining edges. A separation between two sinks
// can come first (see spreadSinksFirst). A connector at the common end of
// two branches to a flat label can come last (see branchesToFlatLabel).
// A long edge past a fork changes the order at both ends (balanceBypasses).
// To break ties between negative cuts, the connecting edges come first,
// then those sink separations, then the rest in reverse construction order.
// It returns nil when two adjacent ranks
// have no edge between them, so that the tree would not span the graph.
func (g *ranked) initialXTree(edges []nsEdge, byUpper []int, total int) *xTree {
	if len(g.ranks) == 0 {
		return nil
	}
	pos := make([]int, len(g.edges))
	for i, k := range byUpper {
		pos[k] = i
	}
	rank := make([]int, total)
	var first, fs, seps, others []int
	si := 2 * (len(g.edges) + len(g.flats))
	for _, nodes := range g.ranks {
		for i := 0; i+1 < len(nodes); i++ {
			rank[nodes[i+1]] = rank[nodes[i]] + edges[si].minlen
			if g.spreadSinksFirst(edges[si], rank) {
				first = append(first, si)
			} else {
				seps = append(seps, si)
			}
			si++
		}
	}
	isF := make([]bool, len(g.edges))
	// How far apart the ends of edge k lie along the rank, ports included,
	// with the ranks packed.
	packed := slices.Clone(rank)
	gap := func(k int) int {
		eu, el := edges[2*pos[k]], edges[2*pos[k]+1]
		d := (packed[eu.head] - eu.minlen) - (packed[el.head] - el.minlen)
		return max(d, -d)
	}
	for r := 0; r+1 < len(g.ranks); r++ {
		f := -1
		for _, v := range g.ranks[r] {
			for _, k := range g.nodes[v].down {
				if f < 0 || cmp.Or(cmp.Compare(gap(k), gap(f)),
					cmp.Compare(g.nodes[g.edges[k].upper].order, g.nodes[g.edges[f].upper].order),
					cmp.Compare(g.nodes[g.edges[k].lower].order, g.nodes[g.edges[f].lower].order)) < 0 {
					f = k
				}
			}
		}
		if f < 0 {
			return nil
		}
		isF[f] = true
		eu, el := edges[2*pos[f]], edges[2*pos[f]+1]
		shift := (rank[eu.head] - eu.minlen) - (rank[el.head] - el.minlen)
		for _, v := range g.ranks[r+1] {
			rank[v] += shift
		}
	}
	// Each edge node lies at the leftmost of its ends, less their offsets.
	pivots := make([]int, 0, total-1)
	var last []int
	for i := range len(g.edges) + len(g.flats) {
		a, b := 2*i, 2*i+1
		xa, xb := rank[edges[a].head]-edges[a].minlen, rank[edges[b].head]-edges[b].minlen
		rank[edges[a].tail] = min(xa, xb)
		switch {
		case i < len(g.edges) && isF[byUpper[i]]:
			pivots = append(pivots, a, b)
			if g.labelSep != nil && g.branchesToFlatLabel(g.edges[byUpper[i]]) {
				last = append(last, a, b)
			} else {
				fs = append(fs, a, b)
			}
		case xa < xb:
			others = append(others, a)
		default:
			others = append(others, b)
		}
	}
	pivots = append(pivots, seps...)
	pivots = append(pivots, others...)
	pivots = append(pivots, first...)
	slices.Reverse(pivots[len(fs)+len(last):])
	balance := slices.Concat(first, fs, seps, others, last)
	g.balanceBypasses(balance, seps, edges, pos)
	return &xTree{rank: rank, pivots: pivots, balance: balance}
}

// At a fork below the first rank, a long edge on the left can bypass
// the branches on the right and rejoin them at the bottom. The reference
// balances the gap at the join first. At the fork it centers the first
// link of the right branch before balancing its gap from the long edge.
func (g *ranked) balanceBypasses(order, seps []int, edges []nsEdge, pos []int) {
	for _, start := range seps {
		left, right := edges[start].tail, edges[start].head
		b := g.chainNeighbor(left, false)
		if b < 0 || g.nodes[b].real < 0 || len(g.nodes[b].up) != 1 {
			continue
		}
		n := &g.nodes[right]
		if n.real < 0 || len(n.up) != 1 || len(n.down) != 1 {
			continue
		}
		// One step from the fork to b, two to the node on the right.
		fork := g.edges[g.nodes[b].up[0]].upper
		if len(g.nodes[fork].up) == 0 || g.chainNeighbor(g.edges[n.up[0]].upper, false) != fork {
			continue
		}
		// Follow the long edge to the gap two ranks above the join.
		penultimate, last, v := -1, -1, left
		for g.nodes[v].real < 0 {
			penultimate, last, v = last, v, g.edges[g.nodes[v].down[0]].lower
		}
		if penultimate < 0 || penultimate == left || len(g.nodes[v].up) != 2 {
			continue
		}
		end := slices.IndexFunc(order, func(i int) bool { return edges[i].tail == penultimate })
		if end < 0 {
			continue
		}
		e := order[end]
		other := &g.nodes[edges[e].head]
		if other.real < 0 || len(other.down) != 1 || g.chainNeighbor(g.edges[other.down[0]].lower, true) != v {
			continue
		}
		copy(order[1:end+1], order[:end])
		order[0] = e
		i, j := slices.Index(order, start), slices.Index(order, 2*pos[n.down[0]]+1)
		if j > i {
			copy(order[i:j], order[i+1:j+1])
			order[j] = start
		}
	}
}

// When two sinks need more room than the leaves between their long
// branches, the reference spreads the sinks before centering the pair.
// Compare the two gaps with the ranks still packed.
func (g *ranked) spreadSinksFirst(e nsEdge, packed []int) bool {
	var x [2]int
	for i, v := range [2]int{e.tail, e.head} {
		n := &g.nodes[v]
		if len(n.up) != 2 || len(n.down)+len(n.flat) != 0 {
			return false
		}
		inner, outer := g.edges[n.up[0]].upper, g.edges[n.up[1]].upper
		innerOnLeft := i == 1
		if (g.nodes[inner].order < g.nodes[outer].order) != innerOnLeft {
			inner, outer = outer, inner
		}
		leaf, next := g.chainNeighbor(inner, false), g.chainNeighbor(outer, false)
		if leaf < 0 || next < 0 || !g.nodes[leaf].isLeaf() || g.nodes[next].real >= 0 {
			return false
		}
		x[i] = packed[leaf]
	}
	return x[0] < x[1] && x[1]-x[0] < e.minlen
}

// branchesToFlatLabel reports whether e connects a node with a neighbor
// on its left to one of two chains ending at a labeled flat edge. With
// the common end first on its rank the reference centers it as usual.
func (g *ranked) branchesToFlatLabel(e redge) bool {
	upper, lower := &g.nodes[e.upper], &g.nodes[e.lower]
	var ends [2]int
	switch {
	case upper.real >= 0 && upper.order > 0 && len(upper.down) == 2:
		for i, k := range upper.down {
			ends[i] = g.chainNeighbor(g.edges[k].lower, true)
		}
	case lower.real >= 0 && lower.order > 0 && len(lower.up) == 2:
		for i, k := range lower.up {
			ends[i] = g.chainNeighbor(g.edges[k].upper, false)
		}
	default:
		return false
	}
	return g.labelSep[ends] > 0 || g.labelSep[[2]int{ends[1], ends[0]}] > 0
}

// solveConnected solves a network simplex problem whose graph may not be
// connected: each component is solved on its own.
func solveConnected(ctx context.Context, n int, edges []nsEdge, search int, mode balanceMode) ([]int, error) {
	var re []rankEdge
	for _, e := range edges {
		re = append(re, rankEdge{tail: e.tail, head: e.head})
	}
	sol := make([]int, n)
	for _, nodes := range components(n, re) {
		local := make(map[int]int, len(nodes))
		for i, v := range nodes {
			local[v] = i
		}
		var sub []nsEdge
		for _, e := range edges {
			if _, ok := local[e.tail]; ok {
				sub = append(sub, nsEdge{tail: local[e.tail], head: local[e.head], minlen: e.minlen, weight: e.weight})
			}
		}
		r, err := newSimplex(ctx, len(nodes), sub, search).solve(mode)
		if err != nil {
			return nil, err
		}
		for i, v := range nodes {
			sol[v] = r[i]
		}
	}
	return sol, nil
}

// placeY returns the y coordinate of each rank, y growing upward, with rank
// 0 at the top: the bottom rank's center is half its height above 0, and
// neighboring ranks are ranksep apart between the bottom of the upper one
// and the top of the lower one, and at least minGap[r] apart when minGap is
// not nil.
func (g *ranked) placeY(height []float64, ranksep float64, minGap []float64) []float64 {
	n := len(g.ranks)
	ht := make([]float64, n)
	for r, nodes := range g.ranks {
		for _, v := range nodes {
			ht[r] = max(ht[r], height[v])
		}
	}
	y := make([]float64, n)
	if n == 0 {
		return y
	}
	y[n-1] = half(ht[n-1])
	for r := n - 2; r >= 0; r-- {
		d := half(ht[r+1]) + ranksep + half(ht[r])
		if minGap != nil {
			d = max(d, minGap[r])
		}
		y[r] = y[r+1] + d
	}
	return y
}
