# dot-layout Specification

## Purpose

Computes the positions of nodes and the routes of edges as the Graphviz `dot` layout engine does, for graphs without compass points, table cells with content and HTML-like labels other than table labels, with text measured from bundled font metrics.

## Requirements

### Requirement: Ranking

The system SHALL place every node on a rank so that, for every edge with `constraint=true` (the default), the rank of its head minus the rank of its tail is at least the edge's `minlen` (default 1), except where the requirement "Ranking with clusters" allows otherwise. Among such placements, it SHALL keep edges short, each edge weighed by its `weight` (default 1), as the network simplex ranking of Gansner et al. does; an edge of `weight` 0 SHALL NOT pull its ends together. Edges with `constraint=false` SHALL NOT affect ranks. A graph with cycles SHALL be laid out: edges reversed for ranking SHALL still be drawn from their tail to their head.

#### Scenario: Shortest ranking

- **WHEN** the graph is `digraph { a -> b -> c; a -> c }`
- **THEN** `a`, `b` and `c` are on three consecutive ranks

#### Scenario: Minimum length

- **WHEN** the graph is `digraph { a -> b [minlen=2] }`
- **THEN** `b` is two ranks below `a`

#### Scenario: Edge of length zero

- **WHEN** the graph is `digraph { a -> b [minlen=0] }`
- **THEN** `a` and `b` are on the same rank

#### Scenario: Edge that does not constrain

- **WHEN** the graph is `digraph { a -> b [constraint=false] }`
- **THEN** `a` and `b` are on the same rank, and the edge is drawn

#### Scenario: Cycle

- **WHEN** the graph is `digraph { a -> b -> a }`
- **THEN** the layout has two ranks, and each edge has its arrowhead at its own head

#### Scenario: Heavy edge kept short

- **WHEN** the graph is `digraph { a -> b -> c -> d; a -> e [weight=5]; e -> d }`
- **THEN** `e` is on the rank of `b`, right below `a`, while without the weight it is on the rank of `c`

### Requirement: Rank direction

Ranks SHALL run from top to bottom for `TB` (the default), bottom to top for `BT`, left to right for `LR` and right to left for `RL`. Reversing the flow on one axis SHALL preserve the order within a rank, the meaning of rank constraints and the identity of each edge's head and tail. Text SHALL remain upright.

#### Scenario: Left to right

- **WHEN** the graph is `digraph { rankdir=LR; a -> b }`
- **THEN** `b` is to the right of `a`, at the same height

#### Scenario: One edge in each direction

- **WHEN** the graph is `digraph { a -> b }` with each supported `rankdir` in turn
- **THEN** `b` is below `a` for TB, above it for BT, to its right for LR and to its left for RL, with the other coordinate equal

#### Scenario: A fork between constrained ranks

- **WHEN** the graph has `{ rank=source; s } { rank=sink; t } s -> a; s -> b; a -> t; b -> t`
- **THEN** `s` is first and `t` last in the direction of flow. The middle rank has `a` left of `b` in TB and BT and above `b` in LR and RL

#### Scenario: Two different arrowheads

- **WHEN** the graph has `a -> b [dir=both, arrowtail=empty, label="ab"]` in BT and RL
- **THEN** the outlined tail points toward `a`, the filled head points toward `b` and the curve runs from the tail base to the head base

### Requirement: Order within ranks

The system SHALL order the nodes of each rank to reduce edge crossings, with the median and transposition heuristics of Gansner et al. When no edge decides between two nodes, the system SHALL keep their input order. As the reference does, the initial order SHALL take the sources of each component in the order of a depth-first search of it from its first node, along the edges down before those up, and the sort by medians SHALL swap the nodes with equal medians on the passes down, so that between orders with the same number of crossings the system chooses the reference's order in the scenarios below. `remincross` and `searchsize` SHALL be accepted.

#### Scenario: Crossing removed

- **WHEN** the graph is `digraph { a; b; c; d; a -> d; b -> c }`
- **THEN** the drawing has no edge crossing

#### Scenario: Input order of unconnected nodes

- **WHEN** the graph is `digraph { a; b; c }`
- **THEN** `a`, `b` and `c` are placed from left to right in that order

#### Scenario: Orders with the same crossings

- **WHEN** the graph is `digraph { a -> b [label="LLLLLL"]; a -> c; d -> b }`
- **THEN** `a` lies left of `d`, and `c` left of `b`, as the reference orders them

#### Scenario: Sources in the order of a search

- **WHEN** the graph is `digraph { f -> g; c -> f; b -> g }`
- **THEN** `b` lies left of `f`, as the reference orders them

### Requirement: Separation

Within a rank, adjacent nodes SHALL be at least `nodesep` apart (in inches, default 0.25, minimum 0.02). Adjacent ranks SHALL be at least `ranksep` apart (in inches, default 0.5, minimum 0.02), measured between the bottom of the nodes of one rank and the top of the nodes of the next. Nodes SHALL NOT overlap.

#### Scenario: Node separation

- **WHEN** the graph is `digraph { nodesep=1; a; b }`
- **THEN** the gap between the boxes of `a` and `b` is at least 72 points

### Requirement: Positioning

Within the separation constraints, the system SHALL place nodes to keep edges short and straight, each edge weighed by its `weight` (default 1) times the factor of Gansner et al. for the virtual nodes it joins, as the positioning of Gansner et al. does. Among positions of equal cost, the system SHALL choose as the reference does in the scenarios below: it SHALL start from the initial feasible tree of section 4.3 of Gansner et al., and balance the parts of the tree whose cut value is zero in the order of the tree's edges.

#### Scenario: Straight chain

- **WHEN** the graph is `digraph { a -> b -> c }`
- **THEN** `a`, `b` and `c` have the same horizontal position

#### Scenario: Heavy edge kept straight

- **WHEN** the graph is `digraph { a -> b; a -> c [weight=10] }`
- **THEN** `a` has the horizontal position of `c`, and `b` lies left of them

#### Scenario: Heavy edge across ranks

- **WHEN** the graph is `digraph { a -> b -> c; a -> c [weight=5] }`
- **THEN** `a` and `c` have the same horizontal position, right of `b`

#### Scenario: Head between two tails

- **WHEN** the graph is `digraph { a -> x; c -> y; b -> x; d -> y }`
- **THEN** `x` lies halfway between `a` and `b`, and `y` halfway between `c` and `d`

### Requirement: Node size and shape

Unless the shape has a specific sizing rule below, a node SHALL be at least `width` wide and `height` high (in inches, defaults 0.75 and 0.5), and SHALL grow to fit its label with margins. The shapes SHALL be drawn as documented by Graphviz:

- `rect`, `box`, `rectangle`: a rectangle
- `box3d`: a rectangle with a depth of 4 points drawn inside it, at its upper right, sized as a rectangle
- `ellipse`, `oval`: an ellipse
- `circle` uses a single diameter large enough for the label with margins. Its minimum is the smaller default dimension when neither dimension is set, the given dimension when only one is set, and the larger of the two when both are set
- `doublecircle` uses the same inner circle as `circle` with identical attributes. The outer radius SHALL be four points larger. The outer diameter determines node size and spacing. Ordinary edges SHALL clip at the outer circle with the usual allowance for the stroke
- `diamond`, `hexagon`, `octagon`: the regular polygons of the documentation
- `record`: a rectangle subdivided into fields
- `point`: a small filled circle, sized only by `width` and `height`, without its label
- `plaintext` and `none` draw the label without an outline and use the size minima and margins of a rectangle
- `plain` has no outline and SHALL take the measured width and height of its label without node margins or minima, even with explicit `width` or `height`

With `style=rounded`, a `rect`, `box`, `rectangle` or `record` node SHALL have rounded corners whose radius is a third of its smaller side, at most 12 points. A rounded `diamond` SHALL retain its width and height, with its corners rounded along the sloping sides.

#### Scenario: Label wider than the node

- **WHEN** a node has `label="a fairly long label"` and the default `width`
- **THEN** the node is wider than 0.75 inches and its label fits inside its outline

#### Scenario: Node without a label

- **WHEN** a node has `shape=rect, label="", width=2, height=1`
- **THEN** the node is a rectangle 144 points wide and 72 points high

#### Scenario: Rounded rectangle

- **WHEN** a node has `shape=rect, style=rounded, label="", width=1, height=0.5`
- **THEN** its outline is a 72 by 36 points rectangle whose corners are rounded with a radius of 12 points

#### Scenario: Point

- **WHEN** a node has `shape=point, label="x"`
- **THEN** the node is drawn as a filled circle and the text `x` is not drawn

#### Scenario: Box with depth

- **WHEN** a node has `shape=box3d, label="", width=2, height=1`
- **THEN** the node is 144 points wide and 72 points high, and its front face is 140 by 68 points, at its lower left

#### Scenario: Rounded diamond

- **WHEN** a node has `shape=diamond, label="", width=1, height=0.5, style=rounded`
- **THEN** its layout box remains 72 by 36 points and its outline rounds all four corners with cubic curves

#### Scenario: Explicit size on borderless text

- **WHEN** three nodes with `label="A", width=2, height=1` have shapes `plain`, `none` and `plaintext` in the default font
- **THEN** the `plain` node measures 0.14042 by 0.23333 inches to the precision of plain output, and the other two measure 2 by 1 inches

#### Scenario: Two lines without node margins

- **WHEN** the label is `"A\nB"` in the default font
- **THEN** the `plain` node is 33.6 points high and the `none` and `plaintext` nodes with default sizes are 41.6 points high

#### Scenario: Empty plain label

- **WHEN** the input is `digraph { a [shape=plain label=""] }`
- **THEN** the node remains in the graph at the origin with zero width and height and the layout bounding box is `0,0,0,0`

#### Scenario: Plain node sized by a table

- **WHEN** a `plain` node with `width=2 height=1` contains an HTML table with one fixed 18 by 11 point cell, zero borders, zero spacing and zero padding
- **THEN** the node is 18 by 11 points, and the same table in a `none` node with those dimensions occupies a node of 144 by 72 points

#### Scenario: Double circle around an empty label

- **WHEN** `digraph { node [label=""]; a [shape=doublecircle]; b [shape=circle] }` is laid out
- **THEN** the diameters of `a` and `b` are 44 and 36 points respectively

#### Scenario: Explicit dimensions set the inner minimum

- **WHEN** a `doublecircle` node with an empty label has only `height=0.25`
- **THEN** the outer diameter is 26 points
- **AND** with both `width=1` and `height=0.75` the outer diameter is 80 points

#### Scenario: Label determines the inner circle

- **WHEN** nodes of shapes `circle` and `doublecircle` use the default font, default dimensions and `label="A\nB"`
- **THEN** their diameters in plain output are 0.8171 and 0.92821 inches respectively

#### Scenario: Edges attach to the outer circle

- **WHEN** `digraph { rankdir=LR; node [shape=doublecircle label=""]; a -> b [arrowhead=none] }` is rendered as `plain`
- **THEN** the first and last x coordinates of the edge are about 0.61547 and 1.1071 inches
- **AND** setting `penwidth=6` on both nodes moves them to about 0.65037 and 1.0701 inches with the same node centers and sizes

### Requirement: Text size

The width of text SHALL come from font metric tables bundled with the system, scaled by `fontsize` (default 14), never from fonts installed on the machine. A line SHALL be 1.2 times the font size high. `fontname` (default `Times-Roman`) SHALL select the metrics as the reference does, comparing names without regard to case:

- `Times`, `Times-Roman`, `Times New Roman` and `Liberation Serif` select the Times metrics
- `Helvetica`, `Arial`, `Liberation Sans`, `Arimo`, `Nimbus Sans` and `FreeSans` select the Helvetica metrics
- `Courier`, `Courier New`, `Liberation Mono`, `Cousine`, `Nimbus Mono` and `FreeMono` select the Courier metrics
- any other name, including a name with a weight or a slant such as `Helvetica-Bold`, selects the Times metrics

Every byte of a non-ASCII character SHALL be as wide as a space, as in the reference.

#### Scenario: Monospaced font

- **WHEN** two nodes have `fontname="Courier"` and the labels `iiii` and `WWWW`
- **THEN** both labels have the same width

#### Scenario: Weight in the font name

- **WHEN** a label is set in `fontname="Helvetica-Bold"`
- **THEN** it has the width it has in `fontname="Times-Roman"`

#### Scenario: Non-ASCII character

- **WHEN** a label is `é`, two bytes in UTF-8
- **THEN** it is as wide as two spaces

#### Scenario: Font size

- **WHEN** a label is set in `fontsize=28` instead of `fontsize=14`
- **THEN** the text is twice as wide

### Requirement: Edge routing

With `splines=spline` (the default), edges SHALL be smooth curves made of cubic Bezier segments. With `splines=polyline`, edges SHALL be made of straight segments. Before shortening for arrows, edges SHALL attach at the stroked outlines of their nodes or at their ports, within the clipping tolerance of the reference. Edges SHALL be routed around nodes other than their own, and edges between the same two nodes SHALL be drawn as distinct curves. An edge from a node to itself SHALL be drawn as a loop beside the node. An edge between two nodes of the same rank SHALL be drawn between them; when they are not neighbors, it SHALL pass the intervening nodes on the side facing the first rank, with the clearance of the reference curve, and the drawing's box SHALL include it. As section 5.1.1 of Gansner et al. describes, the shorter edges SHALL be routed first, and an edge routed SHALL keep those routed after it clear of its curve rather than of its virtual nodes.

#### Scenario: Edge avoids a node

- **WHEN** the graph is `digraph { a -> b -> c; a -> c }`
- **THEN** the edge `a -> c` does not pass through `b`

#### Scenario: Two edges between the same nodes

- **WHEN** the graph is `digraph { a -> b; a -> b }`
- **THEN** the two edges are drawn as two different curves

#### Scenario: Self loop

- **WHEN** the graph is `digraph { a -> a }`
- **THEN** the edge is a loop that starts and ends on the outline of `a`

#### Scenario: Polyline

- **WHEN** the graph has `splines=polyline`
- **THEN** every edge is made of straight segments

#### Scenario: Label clear of an edge routed before

- **WHEN** the graph is `digraph { l -> m; x -> r; x -> l [label="LLLLLL"] }`
- **THEN** the center of the label lies 28 points right of the center of `l`, within 2 points, as the reference puts it

#### Scenario: Flat edge over a node

- **WHEN** the graph is `digraph { a -> c [minlen=0]; b -> c [minlen=0] }`
- **THEN** the curve of `a -> c` goes over `b`, and the drawing is 60 points high, within 2%, where its nodes are 36 points high

#### Scenario: Flat edge past an intervening node

- **WHEN** the input has `{rank=same; a; b; c} a -> b; b -> c; a -> c`
- **THEN** the curve from `a` to `c` clears `b` above it in TB, below it in BT, to its left in LR and to its right in RL

#### Scenario: Straight edge without an arrow

- **WHEN** the input is `digraph { a -> b [arrowhead=none] }` with default ellipses or with `node [shape=box]`
- **THEN** all four points of the cubic have x = 27 and their y coordinates are 71.697, 60.846, 46.917 and 36.104 points, within 0.01 points

#### Scenario: Changing the rank gap

- **WHEN** the same edge between ellipses has `ranksep=0.75` on the graph
- **THEN** the curve runs from y = 89.614 to y = 36.35, and with `ranksep=1` it runs from y = 107.97 to y = 36.341, within 0.01 points

#### Scenario: Thick node strokes

- **WHEN** the input is `digraph { node [penwidth=5]; a -> b [dir=none] }`
- **THEN** the curve runs from y = 69.501 to y = 38.394, within 0.01 points

#### Scenario: Box, diamond and record

- **WHEN** the input is the `documentation-styles` conformance case
- **THEN** the first curve runs from y = 183.1 to y = 158.94 and the second from y = 111.1 to y = 86.714, within 0.01 points
- **AND** the drawing retains its box of 97.967 by 219.4 points, within 0.01 points

### Requirement: Arrowheads

`dir` SHALL decide which ends get an arrowhead: `forward` (the default in a directed graph) the head, `back` the tail, `both` both and `none` neither. `arrowhead` and `arrowtail` SHALL select the shape at each end: `normal` (the default) a filled triangle, `empty` an outlined triangle, `none` no arrowhead. `arrowsize` (default 1) SHALL scale the arrowheads. The visible curve SHALL stop near the base of each arrow as in the reference. The arrow SHALL keep its size and position relative to the attachment even when the gap is too short to fit both arrows. With a `penwidth` wider than 1 point, the arrowhead SHALL stop short of its node so that its stroked tip touches the node, and an arrowhead of a `penwidth` wider than 4 points SHALL be wider by the ratio of the `penwidth` to 4, as the reference draws them.

#### Scenario: Arrow at the tail

- **WHEN** an edge `a -> b` has `dir=back`
- **THEN** the arrowhead is at `a` and there is none at `b`

#### Scenario: Empty arrowhead

- **WHEN** an edge has `arrowhead=empty`
- **THEN** its arrowhead is an outlined triangle

#### Scenario: Wider pen

- **WHEN** an edge `a -> b` has `penwidth=3`
- **THEN** the tip of its arrowhead is 3 points further from `b` than with `penwidth=1`, and the arrowhead keeps its size

#### Scenario: Normal arrow and visible curve

- **WHEN** the input is `digraph { a -> b }`
- **THEN** the visible curve ends at y = 47.536, the triangle base is at y = 47.62 and its tip is at y = 37.62, within 0.01 points

#### Scenario: Arrows at both ends

- **WHEN** the input is `digraph { a -> b [dir=both] }`
- **THEN** the four y coordinates of the visible cubic are 60.24, 56.012, 51.659 and 47.438, within 0.01 points
- **AND** with `rankdir=RL` the four x coordinates are 78.179, 74.045, 69.837 and 65.705, within 0.01 points

#### Scenario: Two large arrows on a short edge

- **WHEN** the input is `digraph { a -> b [dir=both, arrowsize=4] }`
- **THEN** both triangles are drawn and a short cubic remains from y = 36.358 to y = 36.231, within 0.01 points

### Requirement: Invisible edges

An edge with `style=invis` SHALL take part in the layout and SHALL NOT be drawn.

#### Scenario: Invisible edge

- **WHEN** the graph is `digraph { a -> b [style=invis] }`
- **THEN** `b` is one rank below `a`, and no edge is drawn

### Requirement: Graph label

A plain-text `label` on the graph SHALL be drawn below the drawing, which SHALL grow to make room for it. With `labeljust=c` (the default) the label SHALL be centered, with `labeljust=l` at the left and with `labeljust=r` at the right of the drawing.

#### Scenario: Graph label

- **WHEN** the graph is `digraph { label="Title"; a }`
- **THEN** `Title` is drawn below `a`, centered horizontally

#### Scenario: Graph label at the left

- **WHEN** the graph is `digraph { label="Title"; labeljust=l; a -> b; a -> c }`
- **THEN** `Title` is drawn below the drawing, at its left

### Requirement: Ranking with clusters

The system SHALL rank a graph with clusters cluster by cluster, as the reference does by default (Graphviz documentation of `newrank`): each cluster is ranked on its own, innermost clusters first, and is then ranked in its parent as one block that keeps the relative ranks of its nodes. Edges between a node inside a cluster and a node outside it SHALL constrain the rank of the whole block, so the head of such an edge can be on a rank above its tail.

#### Scenario: Cluster ranked as a block

- **WHEN** the graph is `digraph { subgraph cluster_a { a; b } a -> c -> d -> b }`
- **THEN** `a` and `b` are on the same rank, `c` is one rank below them and `d` two ranks below them

### Requirement: Rank constraints

On ordinary subgraphs, `rank` SHALL group nodes on one rank (`same`), the first (`min`, `source`) or last (`max`, `sink`) at the enclosing level. Only the first or last groups may share a source or sink rank, respectively. Count a child cluster by its first rank. An edge from a source into a child SHALL count its endpoint's offset, allowing the child to start alongside the source. The root and clusters SHALL ignore their own `rank`.

#### Scenario: Same rank

- **WHEN** the graph is `digraph { a -> b -> c; { rank=same; a; c } }`
- **THEN** `a` and `c` are on the same rank, and `b` is one rank below them

#### Scenario: Minimum rank

- **WHEN** the graph is `digraph { a -> b -> c; d -> e; { rank=min; d } }`
- **THEN** `d` is on the rank of `a`

#### Scenario: Source

- **WHEN** the graph is `digraph { a -> b -> c; d -> e; { rank=source; d } }`
- **THEN** `d` is alone on the first rank, and `a` and `e` are on the second rank

#### Scenario: Sink

- **WHEN** the graph is `digraph { a -> b -> c; d; { rank=sink; d } }`
- **THEN** `d` is alone on the last rank, one rank below `c`

#### Scenario: Source inside a cluster

- **WHEN** the graph is `digraph { x -> a; subgraph cluster_c { a -> b -> c; d; { rank=source; d } } }`
- **THEN** `d` is alone on the first rank of `cluster_c`, and `a` is one rank below `d`

#### Scenario: Rank on a cluster

- **WHEN** the graph is `digraph { subgraph cluster_x { rank=same; a -> b } }`
- **THEN** `b` is one rank below `a`

#### Scenario: Sink beside a nested cluster

- **WHEN** the graph is `digraph { subgraph cluster1 { {rank=source; s} {rank=sink; z} subgraph cluster2 { a -> b -> c } } }`
- **THEN** the ranks from top to bottom are `s`, `a`, `b` with `z`, and `c`

#### Scenario: Source linked into a nested cluster

- **WHEN** the graph is `digraph { subgraph cluster1 { {rank=source; s} {rank=sink; z} subgraph cluster2 { a -> b -> c } } s -> b }`
- **THEN** the ranks from top to bottom are `s` with `a`, `b` with `z`, and `c`

### Requirement: Cluster boxes

Each drawn cluster SHALL be drawn as a rectangle, its box, that contains the nodes of the cluster and the routes of the edges between them, with a margin of 8 points around them, the documented default. The box of a nested cluster SHALL be inside the box of its parent, the boxes of sibling clusters SHALL NOT overlap, and nodes that do not belong to a cluster SHALL be outside its box. An edge with no end inside a cluster SHALL be routed outside its box. The box SHALL be drawn in the cluster's `color`, black by default.

#### Scenario: Margin

- **WHEN** the graph is `digraph { subgraph cluster_a { a } }`
- **THEN** the box of `cluster_a` is 70 by 52 points, 8 points larger than `a` on each side

#### Scenario: Nested clusters

- **WHEN** the graph is `digraph { subgraph cluster_a { subgraph cluster_b { a } c } }`
- **THEN** the box of `cluster_b` is inside the box of `cluster_a`, and `c` is outside the box of `cluster_b`

#### Scenario: Sibling clusters

- **WHEN** the graph is `digraph { subgraph cluster_a { a } subgraph cluster_b { b } }`
- **THEN** the boxes of `cluster_a` and `cluster_b` do not overlap

#### Scenario: Edge around a cluster

- **WHEN** the graph is `digraph { a -> d; a -> b; b -> d; subgraph cluster_x { b } }`
- **THEN** the edge `a -> d` does not cross the box of `cluster_x`

#### Scenario: Cluster color

- **WHEN** a cluster has `color="#FF0000"`
- **THEN** its box is drawn in red

### Requirement: Cluster labels

A cluster SHALL contain its plain-text or table `label` inside its box above its nodes, except in BT where the label goes below them. The box SHALL grow to fit the label. Plain text SHALL use the cluster's `fontname`, `fontsize` and `fontcolor`. `labeljust=c` (the default) SHALL center the label. `l` and `r` SHALL align it to the left and right respectively, with the two sides exchanged in RL.

#### Scenario: Label at the top

- **WHEN** the graph is `digraph { subgraph cluster_a { label="Group"; a } }`
- **THEN** `Group` is drawn inside the box of `cluster_a`, centered, above `a`

#### Scenario: Label at the left

- **WHEN** a cluster has `label="T"` and `labeljust=l`
- **THEN** `T` is drawn at the left of the top of the box

#### Scenario: Label wider than the nodes

- **WHEN** the graph is `digraph { subgraph cluster_a { label="Long cluster title"; a } }`
- **THEN** the box of `cluster_a` is wider than the label

#### Scenario: Table label of a cluster

- **WHEN** a cluster holding a 72 by 36 points node has `label=<<TABLE BGCOLOR="#000007" FIXEDSIZE="TRUE" WIDTH="51" HEIGHT="11"><TR><TD></TD></TR></TABLE>>`
- **THEN** the table is drawn centered at the top of the box, and the box is 88 by 71 points

#### Scenario: Nested cluster titles in bottom-to-top flow

- **WHEN** a BT graph labeled `Root` contains a cluster labeled `Outer` around a cluster labeled `Inner` containing `a -> b`
- **THEN** the root title is below both boxes. Each cluster title sits inside its lower border, with the inner box above `Outer` and both nodes above `Inner`

#### Scenario: Graph and cluster justification in right-to-left flow

- **WHEN** the input is `digraph { rankdir=RL; label="G"; labeljust=l; subgraph cluster_a { label="C"; a -> b } }`
- **THEN** `G` is at the lower left of the graph and `C` at the upper right inside the cluster. With `labeljust=r` they move to the lower right and upper left respectively

### Requirement: Edge labels

The `label` of an edge between two ranks SHALL be drawn beside the edge, halfway between its ends, with its left side on the edge, and SHALL take room in the layout, as the reference's off-center virtual nodes do (Gansner et al., section 5.3), so that it overlaps no node, edge or other label. As the reference does, a graph with at least one edge label SHALL have its ranks laid out with a rank between every two of its ranks, half `ranksep` apart from them, and each edge label SHALL lie on the rank halfway along its edge. The label SHALL be set in the edge's `fontname`, `fontsize` and `fontcolor`. In LR and RL, the label SHALL lie above the edge. Two edges with labels between the same nodes SHALL be drawn as two curves, each with its own label.

#### Scenario: Label beside the edge

- **WHEN** the graph is `digraph { a -> b [label="x"] }`
- **THEN** `x` is drawn between `a` and `b`, its left side on the edge, and `a` is farther above `b` than in `digraph { a -> b }`

#### Scenario: Ranks of the other edges

- **WHEN** the graph is `digraph { a -> b [label="x"]; c -> d }`
- **THEN** `c` is on the rank of `a` and `d` on the rank of `b`

#### Scenario: Font of an edge label

- **WHEN** an edge has `label="x"`, `fontname="Helvetica"`, `fontsize=20` and `fontcolor="#FF0000"`
- **THEN** `x` is set in Helvetica, 20 points, in red

#### Scenario: Left to right

- **WHEN** the graph is `digraph { rankdir=LR; a -> b [label="x"] }`
- **THEN** `x` is drawn above the edge, between `a` and `b`

#### Scenario: Two labeled edges between the same nodes

- **WHEN** the graph is `digraph { a -> b [label="x"]; a -> b [label="y"] }`
- **THEN** the two edges are two different curves, `x` beside one and `y` beside the other

#### Scenario: Label across reversed ranks

- **WHEN** the graph has `a -> b [label="edge"]`
- **THEN** the label is between the node centers, to the right of the vertical edge in BT and above the horizontal edge in RL

### Requirement: Labels of flat edges and loops

The first flat edge label SHALL lie between the ends on the side facing the first rank. The ends SHALL be far enough apart for the label to fit. When the edge has a port at an end, its label SHALL lie where the reference puts it, which can be higher above the edge or below it. The label of an edge from a node to itself SHALL be drawn beside its loop, beyond the loop's far side.

#### Scenario: Flat edge

- **WHEN** the graph is `digraph { a -> b [minlen=0, label="flat"] }`
- **THEN** `flat` is drawn above the edge, between `a` and `b`, and `a` and `b` are farther apart than in `digraph { a -> b [minlen=0] }`

#### Scenario: Loop

- **WHEN** the graph is `digraph { a -> a [label="loop"] }`
- **THEN** `loop` is drawn to the right of the loop

#### Scenario: Flat edge from a port

- **WHEN** the graph is `digraph { a [shape=plaintext, label=<<TABLE><TR><TD PORT="p" WIDTH="40" HEIGHT="30"></TD></TR></TABLE>>]; a:p -> b [minlen=0, label="L"] }`
- **THEN** the label is 8.5 points higher than the label of the same edge without the port, within a point, and the drawing is higher than without the port

#### Scenario: A single flat label in all directions

- **WHEN** the graph has `a -> b [minlen=0, label="flat"]`
- **THEN** the label is above the edge in TB, below it in BT, to the left in LR and to the right in RL

#### Scenario: Loop orientation

- **WHEN** the graph has `a -> a [label="loop"]`
- **THEN** the loop and its label are to the right of the node in TB and BT and above it in LR and RL

### Requirement: External labels

The `xlabel` of nodes and edges, and the `headlabel` and `taillabel` of edges, SHALL be placed after the layout, without moving any node or edge, next to their object, as the reference places them when `labelangle` and `labeldistance` are not set: the `xlabel` of a node outside the node, initially at its upper left in TB, lower left in BT and LR, and lower right in RL; the `xlabel` of an edge beside the middle of the edge; a `headlabel` where the edge reaches its head and a `taillabel` where it leaves its tail, on the side of the edge. They SHALL be set in the object's `fontname`, `fontsize` and `fontcolor`, and the drawing SHALL grow to hold them.

#### Scenario: Node xlabel

- **WHEN** the graph is `digraph { a [xlabel="X"] }`
- **THEN** `X` is drawn outside `a`, left of and above it, and the drawing is wider than without it

#### Scenario: Head and tail labels

- **WHEN** the graph is `digraph { a -> b [headlabel="H", taillabel="T"] }`
- **THEN** `H` is drawn next to the end of the edge at `b` and `T` next to its start at `a`, and `a` and `b` are where they are in `digraph { a -> b }`

#### Scenario: Edge xlabel

- **WHEN** the graph is `digraph { a -> b [xlabel="X"] }`
- **THEN** `X` is drawn beside the middle of the edge, and `a` and `b` are where they are in `digraph { a -> b }`

#### Scenario: External label on an isolated node

- **WHEN** the graph has only `a [xlabel="X"]`
- **THEN** `X` is wholly outside the node at the upper left in TB, lower left in BT and LR, and lower right in RL. The drawing contains both the node and its label

#### Scenario: An external label at the curve midpoint

- **WHEN** the graph has only `a -> b [xlabel="ext"]`
- **THEN** the label center is above and left of the curve midpoint in TB, below and left in BT and LR, and below and right in RL

#### Scenario: External labels on a reversed edge

- **WHEN** the graph has `a -> b [headlabel="hh", taillabel="tt"]`
- **THEN** the head label is near `b` and above the tail label in BT and to its left in RL. The tail label remains near `a`

#### Scenario: Three labels on a short edge

- **WHEN** the edge above also has `xlabel="ext"`
- **THEN** the two end labels keep their positions. The external label at the midpoint moves to the right of the edge in TB and BT and above it in LR and RL, clear of both end labels

### Requirement: Same tail

Edges that have the same tail and the same `sametail` value SHALL leave the tail from one point of its outline, as documented by Graphviz.

#### Scenario: Shared tail point

- **WHEN** the graph is `digraph { a -> b [sametail=t]; a -> c [sametail=t]; a -> d }`
- **THEN** the edges to `b` and to `c` start at the same point, and the edge to `d` starts elsewhere

### Requirement: Table label size

A table label SHALL be laid out as the reference lays it out:

- a cell is `WIDTH` by `HEIGHT` points when its `FIXEDSIZE` is `TRUE`; otherwise it is at least that, and at least as large as its padding and its border on both sides
- a column is as wide as its widest cell, and a row as high as its highest cell; a cell that spans several columns and is wider than they are, with the spacing between them, widens them by equal parts, in fractions of a point if need be, the spanning cells taken in the order of the cells; every cell fills its row and its columns
- `CELLSPACING` separates the cells from each other and from the border of the table; `BORDER` is the width of the table's border, and `CELLBORDER`, or a cell's own `BORDER`, the width of the cells' borders; a cell that does not set its `CELLPADDING` or `BORDER` takes the table's, a cell's own `CELLSPACING` changes nothing, as in the reference, and the defaults are those of the Graphviz documentation (`BORDER` 1, `CELLBORDER` 1, `CELLSPACING` 2, `CELLPADDING` 2)
- a table with `FIXEDSIZE` set to `TRUE` is `WIDTH` by `HEIGHT` points, even when that is smaller than its content, and a side that it does not give takes the size of its content; any other table is at least `WIDTH` by `HEIGHT` points and at least the size of its content; the cells of a table larger than its content stay at its upper left

`WIDTH` and `HEIGHT` SHALL count in whole points, their fractions dropped, as the reference counts them. A node or a cluster SHALL hold a table label with the margins it gives a text label; an edge label, an `xlabel`, a `headlabel` and a `taillabel` SHALL be the size of the table.

#### Scenario: Node sized by its table

- **WHEN** a node has `shape=rect, width=.01, height=.01, label=<<TABLE BGCOLOR="#000007" FIXEDSIZE="TRUE" WIDTH="18" HEIGHT="11"><TR><TD></TD></TR></TABLE>>`
- **THEN** the node is 34 by 19 points

#### Scenario: Table smaller than its cell

- **WHEN** an edge has `label=<<TABLE WIDTH="30" HEIGHT="10"><TR><TD></TD></TR></TABLE>>`, and another one the same label with `FIXEDSIZE="TRUE"`
- **THEN** the first label is 30 by 12 points, as high as a table of one empty cell, and the second one 30 by 10 points

#### Scenario: Edge label table

- **WHEN** an edge has `label=<<TABLE BGCOLOR="#000009" FIXEDSIZE="TRUE" WIDTH="57" HEIGHT="17"><TR><TD></TD></TR></TABLE>>`
- **THEN** its label is 57 by 17 points, with its left side on the edge

#### Scenario: Default borders, spacing and padding

- **WHEN** a node has `shape=plaintext, label=<<TABLE><TR><TD></TD><TD></TD></TR><TR><TD COLSPAN="2"></TD></TR></TABLE>>`
- **THEN** the table is 20 by 20 points, its upper cells are 6 by 6 points and its lower cell 14 by 6 points

#### Scenario: Spanning cell

- **WHEN** a table without borders, spacing or padding has a row of cells 10 and 20 points wide and a row of one cell 60 points wide that spans both columns
- **THEN** the columns are 25 and 35 points wide

#### Scenario: Cell filling its row

- **WHEN** a table without borders, spacing or padding has one row of a fixed 40 by 20 points cell and a fixed 60 by 30 points cell, in a `plaintext` node
- **THEN** the first cell is drawn 40 by 30 points, and the node is 116 by 38 points

#### Scenario: Borders, spacing and padding

- **WHEN** a table has `BORDER="2" CELLBORDER="3" CELLSPACING="4" CELLPADDING="5"` and one row of an empty cell and a cell with `WIDTH="30"`
- **THEN** the table is 62 by 28 points

#### Scenario: Fractions of a point

- **WHEN** a table without borders, spacing or padding has one row of a fixed cell with `WIDTH="50.9" HEIGHT="20.5"`
- **THEN** the cell is 50 by 20 points

### Requirement: Node ports

When a cell has both exposed and blocked sides, an edge between ranks SHALL attach one point outside the chosen exposed side, in line with the center of the cell. At an interior cell or a cell with all four sides exposed, the curve SHALL be clipped to the cell box. A flat edge SHALL leave or reach the box of the port's cell, aimed at the cell's center. A flat edge between neighbors SHALL go straight from one port to the other. The length of an edge in the x positioning SHALL include the offsets of its ports from the centers of their nodes along the rank, as section 4 of Gansner et al. describes, so that, when nothing else pulls, the node at the other end lies in line with the port. The order of the nodes within a rank SHALL follow the order of the ports that their edges attach to. In LR and RL the offset along the rank is the port's vertical offset. The positions of the cells within the node SHALL stay fixed when the rank direction reverses on the same axis.

#### Scenario: Node in line with a port

- **WHEN** a node `a` has `shape=plaintext, label=<<TABLE BORDER="0" CELLBORDER="0" CELLSPACING="0" CELLPADDING="0"><TR><TD FIXEDSIZE="TRUE" WIDTH="40" HEIGHT="20" PORT="l"></TD><TD FIXEDSIZE="TRUE" WIDTH="60" HEIGHT="30" PORT="r"></TD></TR></TABLE>>` and the graph has `a:r -> b`
- **THEN** `b` lies 20 points right of the center of `a`, under the center of the cell `r`, and the edge starts one point below that cell

#### Scenario: Flat edge between ports

- **WHEN** nodes `a` and `b` have `shape=plaintext` and the same label, a table without borders, spacing or padding of three rows of three empty cells, whose middle cell is a fixed 40 by 20 points cell with `PORT="h"`, and the graph has `a:h -> b:h [minlen=0]`
- **THEN** `a` and `b` are neighbors of one rank, and the edge goes straight from the right side of the cell `h` of `a` to the left side of the cell `h` of `b`

#### Scenario: Order of the ports

- **WHEN** the graph has the node `a` of the "Node in line with a port" scenario and the edges `a:r -> b` and `a:l -> c`
- **THEN** `c` lies left of `b`

#### Scenario: Right cell with bottom-to-top flow

- **WHEN** the graph uses `rankdir=BT` and the two side-by-side cells of the node in the "Node in line with a port" scenario, with `a:r -> b`
- **THEN** `b` lies above `a`, 20 points to the right of its center, and the edge starts one point above the right cell

#### Scenario: Bottom cell with right-to-left flow

- **WHEN** in RL, `a` has a plaintext table with no borders, spacing or padding, two fixed cells 40 points wide stacked vertically, 20 and 30 points high in that order, and the bottom cell has `PORT="b"`
- **THEN** with `a:b -> b`, node `b` is to the left of `a` and 10 points below its center. The edge starts one point to the left of the bottom cell. With `b -> a:b [arrowhead=none]` it ends one point to the right of that cell

#### Scenario: Direct route blocked by another cell

- **WHEN** the stacked table above has `a:b -> b` in BT, or the side-by-side table has `a:r -> b` in RL
- **THEN** the edge leaves the right side of the bottom cell in BT and the bottom of the right cell in RL, clear of the adjacent cell

#### Scenario: Exposed cell with no arrow

- **WHEN** the graph of "Node in line with a port" has `a:r -> b [arrowhead=none]`
- **THEN** all four points have x = 78 and their y coordinates are 75, 61.972, 47.24 and 36.156, within 0.01 points
- **AND** with `rankdir=BT` and the reversed edge `b -> a:r [arrowhead=none]` those points occur in reverse order

#### Scenario: Port in a table with a single cell

- **WHEN** a plaintext node `a` has a table without borders, spacing or padding, with one fixed 40 by 28 point cell named `p`, and the edge is `a:p -> b [dir=none]`
- **THEN** the curve runs from y = 76.161 to y = 36.242 at x = 28, within 0.01 points

### Requirement: Record geometry

A record SHALL arrange its outer fields left to right in TB and BT and top to bottom in LR and RL. Each nested group SHALL switch direction. Fields SHALL fit their text with margins and share the available space along the group's axis. The outer box SHALL honor node size minima. Each separator SHALL span its own group, with only the outer outline rounded for `style=rounded`.

#### Scenario: Vertical stack

- **WHEN** a node has `shape=record, label="{ a | b | c }"` with default sizes
- **THEN** the node measures 54 by 75.4 points, with three stacked fields in order and two horizontal separators

#### Scenario: Nested middle field

- **WHEN** a node has `shape=record, label="left|{top|bottom}|right"`
- **THEN** the middle column has two fields, and the horizontal separator stops at its two borders

#### Scenario: Left to right graph

- **WHEN** the graph has `rankdir=LR` and a record with `label="{ a | b | c }"`
- **THEN** the fields appear from left to right as `a`, `b`, `c` with two vertical separators

#### Scenario: Nested fields under reversal

- **WHEN** the graph contains `a [shape=record, label="A|{B|C}"]`
- **THEN** in TB and BT, `A` is left of the group with `B` above `C`. In LR and RL, `A` is above the group with `B` left of `C`. Reversing the flow on one axis leaves the relative field rectangles and separators unchanged

### Requirement: Geometry of styled objects

Invisible nodes and clusters SHALL occupy the same space as their visible counterparts, including labels. Their contents and incident edges SHALL keep their own visibility. For a node with an outline, explicit pen width SHALL affect clipping without changing its reported size. For `plain`, `none` and `plaintext`, edges SHALL clip to the node rectangle without stroke expansion or to the selected port. Bold alone SHALL change drawing width without moving the edge ends.

#### Scenario: Invisible container and endpoint

- **WHEN** a labeled cluster containing `a -> b` and node b both become invisible
- **THEN** cluster bounds, node positions and edge control points stay unchanged and a and the edge remain visible

#### Scenario: Wide node outlines

- **WHEN** both endpoints of `a -> b` have `penwidth=5` instead of 1
- **THEN** their centers and dimensions stay unchanged and the edge meets each outline about two points farther from the center

#### Scenario: Bold edge and explicit width

- **WHEN** the same edge is drawn with default attributes, with `style=bold`, and with `penwidth=2`
- **THEN** bold keeps the default control points, `penwidth=2` shortens the curve, and both draw the same arrow polygon on a straight edge

#### Scenario: No stroke allowance for a borderless node

- **WHEN** the graph is `digraph { rankdir=LR; a [shape=plain label="A"]; a -> b [arrowhead=none] }` and the pen width of `a` changes from 1 to 6
- **THEN** the first edge point stays at about 0.13874 inches on the x axis
- **AND** with `shape=none` or `shape=plaintext` it stays at about 0.74899 inches, including with a filled background

#### Scenario: A named cell on a plain node

- **WHEN** a `plain` node in TB has a borderless table with no padding or spacing, a fixed 40 by 20 point left cell and a fixed 60 by 30 point right cell with `PORT="r"`, and the edge is `a:r -> b [arrowhead=none]`
- **THEN** the node is 100 by 30 points and the edge starts at the bottom of the right cell, 20 points right of the node center
- **AND** the same edge without a port starts on the vertical center line of the node
