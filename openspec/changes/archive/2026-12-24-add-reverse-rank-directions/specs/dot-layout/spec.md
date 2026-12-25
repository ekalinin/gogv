## MODIFIED Requirements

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

### Requirement: Edge routing

With `splines=spline` (the default), edges SHALL be smooth curves made of cubic Bezier segments. With `splines=polyline`, edges SHALL be made of straight segments. Edges SHALL start and end on the outlines of their nodes, SHALL be routed around nodes other than their own, and edges between the same two nodes SHALL be drawn as distinct curves. An edge from a node to itself SHALL be drawn as a loop beside the node. An edge between two nodes of the same rank SHALL be drawn between them; when they are not neighbors, it SHALL pass the intervening nodes on the side facing the first rank, with the clearance of the reference curve, and the drawing's box SHALL include it. As section 5.1.1 of Gansner et al. describes, the shorter edges SHALL be routed first, and an edge routed SHALL keep those routed after it clear of its curve rather than of its virtual nodes.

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

### Requirement: Node ports

An edge between ranks or a flat edge attached to a port SHALL leave or reach the box of the port's cell, aimed at the cell's center; a flat edge between neighbors SHALL go straight from one port to the other. The length of an edge in the x positioning SHALL include the offsets of its ports from the centers of their nodes along the rank, as section 4 of Gansner et al. describes, so that, when nothing else pulls, the node at the other end lies in line with the port. The order of the nodes within a rank SHALL follow the order of the ports that their edges attach to. In LR and RL the offset along the rank is the port's vertical offset. The positions of the cells within the node SHALL stay fixed when the rank direction reverses on the same axis.

#### Scenario: Node in line with a port

- **WHEN** a node `a` has `shape=plaintext, label=<<TABLE BORDER="0" CELLBORDER="0" CELLSPACING="0" CELLPADDING="0"><TR><TD FIXEDSIZE="TRUE" WIDTH="40" HEIGHT="20" PORT="l"></TD><TD FIXEDSIZE="TRUE" WIDTH="60" HEIGHT="30" PORT="r"></TD></TR></TABLE>>` and the graph has `a:r -> b`
- **THEN** `b` lies 20 points right of the center of `a`, under the center of the cell `r`, and the edge starts at the bottom of that cell

#### Scenario: Flat edge between ports

- **WHEN** nodes `a` and `b` have `shape=plaintext` and the same label, a table without borders, spacing or padding of three rows of three empty cells, whose middle cell is a fixed 40 by 20 points cell with `PORT="h"`, and the graph has `a:h -> b:h [minlen=0]`
- **THEN** `a` and `b` are neighbors of one rank, and the edge goes straight from the right side of the cell `h` of `a` to the left side of the cell `h` of `b`

#### Scenario: Order of the ports

- **WHEN** the graph has the node `a` of the scenario above and the edges `a:r -> b` and `a:l -> c`
- **THEN** `c` lies left of `b`

#### Scenario: Right cell with bottom-to-top flow

- **WHEN** the graph uses `rankdir=BT` and the two side-by-side cells of the node in the "Node in line with a port" scenario, with `a:r -> b`
- **THEN** `b` lies above `a`, 20 points to the right of its center, and the edge starts at the top of the right cell

#### Scenario: Bottom cell with right-to-left flow

- **WHEN** in RL, `a` has a plaintext table with no borders, spacing or padding, two fixed cells 40 points wide stacked vertically, 20 and 30 points high in that order, and the bottom cell has `PORT="b"`
- **THEN** with `a:b -> b`, node `b` is to the left of `a` and 10 points below its center. The edge starts on the left of the bottom cell. With `b -> a:b [arrowhead=none]` it ends on the right of that cell

#### Scenario: Direct route blocked by another cell

- **WHEN** the stacked table above has `a:b -> b` in BT, or the side-by-side table has `a:r -> b` in RL
- **THEN** the edge leaves the right side of the bottom cell in BT and the bottom of the right cell in RL, clear of the adjacent cell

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
